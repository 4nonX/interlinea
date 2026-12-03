//go:build !js

// Package ocr reads the text of PDF pages that are pictures, as from a
// scanner: each page is drawn with PDFium and read with Tesseract, both
// built to WebAssembly and run in wazero, in the language of the text.
// The models of the languages are the tessdata_fast files that come with
// Interlinea (FindModels).
//
// An Engine is a pdf.Recogniser: pdf.UseRecogniser(engine) has every PDF
// read with it. What it reads is kept in a cache folder, so that a PDF is
// read once for its file and again only if the cache is gone, with the
// same result.
package ocr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/4nonX/interlinea/filter/pdf"
	"github.com/4nonX/interlinea/internal/tesseract"
	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
)

// Config is what an Engine is opened with.
type Config struct {
	// Models is the folder of Tesseract's models: eng.traineddata and the
	// other languages', and those of the scripts in script/.
	Models string
	// Cache is the folder where what was read is kept; empty keeps
	// nothing.
	Cache string
	// Workers is how many pages are read at a time, by all the PDFs being
	// read; 0 chooses by the computer's processors.
	Workers int
	// Log is told when an engine starts and stops; nil tells nothing.
	Log *slog.Logger
}

// Engine reads pictures of pages. It is safe for use by many goroutines.
type Engine struct {
	cfg     Config
	slots   chan struct{}
	compile wazero.CompilationCache
	log     *slog.Logger

	mu     sync.Mutex
	idle   []*reader
	alive  int
	closed bool
	stop   chan struct{}

	pdfiumOnce sync.Once
	pdfium     pdfium.Pool
	pdfiumErr  error
}

// reader is a Tesseract engine with a language's model.
type reader struct {
	model string
	e     *tesseract.Engine
	used  time.Time
}

// DPI is how fine pages are drawn to be read: as a scanner reads them.
const DPI = 300

// maxPixels is how many pixels a page is drawn with at most; a larger
// page is drawn coarser.
const maxPixels = 40_000_000

// idleFor is how long an engine nothing reads with is kept.
const idleFor = 3 * time.Minute

// version changes when what is read from the same PDF changes, so the
// cache keeps nothing of before.
const version = "1"

// Open opens an Engine with the models in a folder.
func Open(cfg Config) (*Engine, error) {
	if st, err := os.Stat(filepath.Join(cfg.Models, ModelsIndex)); err != nil || !st.Mode().IsRegular() {
		return nil, fmt.Errorf("%s has no text recognition models (%s)", cfg.Models, ModelsIndex)
	}
	if cfg.Workers <= 0 {
		cfg.Workers = max(1, min(4, runtime.NumCPU()/2))
	}
	log := cfg.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	var compile wazero.CompilationCache
	if cfg.Cache != "" {
		if c, err := wazero.NewCompilationCacheWithDir(filepath.Join(cfg.Cache, "compiled")); err == nil {
			compile = c
		}
	}
	if compile == nil {
		compile = wazero.NewCompilationCache()
	}
	e := &Engine{cfg: cfg, slots: make(chan struct{}, cfg.Workers), compile: compile, log: log, stop: make(chan struct{})}
	go e.reap()
	return e, nil
}

// Knows reports whether there is a model for a language (a BCP 47 tag).
func (e *Engine) Knows(lang string) bool {
	_, ok := e.model(lang)
	return ok
}

// model finds the model for a language: its file's path, without
// ".traineddata", relative to the models.
func (e *Engine) model(lang string) (string, bool) {
	for _, m := range modelFor(lang) {
		if st, err := os.Stat(filepath.Join(e.cfg.Models, filepath.FromSlash(m)+".traineddata")); err == nil && st.Mode().IsRegular() {
			return m, true
		}
	}
	return "", false
}

// Recognise reads pages of a PDF (from 1) in a language: pdf.Recogniser.
func (e *Engine) Recognise(data []byte, pages []int, lang string) ([]pdf.Paragraph, error) {
	model, ok := e.model(lang)
	if !ok {
		return nil, fmt.Errorf("text recognition has no model for %s", lang)
	}
	key := cacheKey(data, pages, model)
	if got, ok := e.cached(key); ok {
		return got, nil
	}
	// A page takes a few seconds; the whole is given time by its pages.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute+time.Duration(len(pages))*time.Minute)
	defer cancel()
	got, err := e.recognise(ctx, data, pages, model)
	if err != nil {
		return nil, err
	}
	e.keep(key, got)
	return got, nil
}

// picture is a page drawn, to be read.
type picture struct {
	index int
	page  int
	pgm   []byte
	dpi   float64
}

func (e *Engine) recognise(ctx context.Context, data []byte, pages []int, model string) ([]pdf.Paragraph, error) {
	pool, err := e.renderer()
	if err != nil {
		return nil, err
	}
	inst, err := pool.GetInstanceWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("the PDF can't be drawn: %w", err)
	}
	defer inst.Close()
	doc, err := inst.OpenDocument(&requests.OpenDocument{File: &data})
	if err != nil {
		return nil, fmt.Errorf("the PDF can't be drawn: %w", err)
	}
	defer inst.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: doc.Document})

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([][]pdf.Paragraph, len(pages))
	pictures := make(chan picture, 2)
	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)
	fail := func(err error) {
		errOnce.Do(func() { firstErr = err; cancel() })
	}
	// The pages are drawn one after another, and read as many at a time
	// as there are readers free.
	go func() {
		defer close(pictures)
		for i, p := range pages {
			pic, err := draw(inst, doc.Document, p)
			if err != nil {
				fail(fmt.Errorf("page %d can't be drawn: %w", p, err))
				return
			}
			pic.index = i
			select {
			case pictures <- pic:
			case <-ctx.Done():
				return
			}
		}
	}()
	for w := 0; w < min(e.cfg.Workers, len(pages)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pic := range pictures {
				if ctx.Err() != nil {
					continue
				}
				paras, err := e.read(ctx, model, pic)
				if err != nil {
					fail(fmt.Errorf("page %d can't be read: %w", pic.page, err))
					continue
				}
				results[pic.index] = paras
			}
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return nil, errors.New("reading the pages took too long")
	}
	var out []pdf.Paragraph
	for _, r := range results {
		out = append(out, r...)
	}
	return out, nil
}

// renderer starts PDFium once.
func (e *Engine) renderer() (pdfium.Pool, error) {
	e.pdfiumOnce.Do(func() {
		e.pdfium, e.pdfiumErr = webassembly.Init(webassembly.Config{
			MinIdle:  0,
			MaxIdle:  1,
			MaxTotal: e.cfg.Workers,
			// No folder of the computer is open to it: it is given the
			// PDF's bytes.
			FSConfig:      wazero.NewFSConfig(),
			RuntimeConfig: wazero.NewRuntimeConfig().WithCompilationCache(e.compile),
			Stdout:        discard{},
			Stderr:        discard{},
		})
		if e.pdfiumErr != nil {
			e.pdfiumErr = fmt.Errorf("PDFium can't be started: %w", e.pdfiumErr)
		}
	})
	return e.pdfium, e.pdfiumErr
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

// draw draws a page in shades of grey, as a PGM picture: at DPI, or
// coarser where the page is large.
func draw(inst pdfium.Pdfium, doc references.FPDF_DOCUMENT, page int) (picture, error) {
	at := requests.Page{ByIndex: &requests.PageByIndex{Document: doc, Index: page - 1}}
	size, err := inst.GetPageSize(&requests.GetPageSize{Page: at})
	if err != nil {
		return picture{}, err
	}
	dpi := float64(DPI)
	if px := size.Width / 72 * dpi * size.Height / 72 * dpi; px > maxPixels {
		dpi *= math.Sqrt(maxPixels / px)
	}
	r, err := inst.RenderPageInDPI(&requests.RenderPageInDPI{Page: at, DPI: int(dpi)})
	if err != nil {
		return picture{}, err
	}
	defer r.Cleanup()
	return picture{page: page, pgm: grey(r.Result.Image), dpi: float64(int(dpi))}, nil
}

// grey writes a picture as a PGM picture in shades of grey: what is
// transparent is white, as on paper.
func grey(img *image.RGBA) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	head := fmt.Sprintf("P5\n%d %d\n255\n", w, h)
	out := make([]byte, len(head)+w*h)
	copy(out, head)
	px := out[len(head):]
	for y := 0; y < h; y++ {
		at := img.PixOffset(b.Min.X, b.Min.Y+y)
		row := img.Pix[at : at+4*w]
		for x := 0; x < w; x++ {
			r, g, bl, a := uint32(row[4*x]), uint32(row[4*x+1]), uint32(row[4*x+2]), uint32(row[4*x+3])
			// Rec. 601 luma of the premultiplied colour, over white.
			l := (299*r+587*g+114*bl)/1000 + 255 - a
			px[y*w+x] = byte(min(l, 255))
		}
	}
	return out
}

// read reads a picture with an engine of the model.
func (e *Engine) read(ctx context.Context, model string, pic picture) ([]pdf.Paragraph, error) {
	select {
	case e.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-e.slots }()
	r, err := e.take(ctx, model)
	if err != nil {
		return nil, err
	}
	hocr, err := r.e.HOCR(ctx, pic.pgm)
	if err != nil {
		// An engine that failed is not used again.
		e.drop(r)
		return nil, err
	}
	e.give(r)
	return paragraphs(hocr, pic.page, pic.dpi)
}

// take finds an idle engine with the model, or starts one: in place of
// the idle engine used longest ago when there are as many as readers.
func (e *Engine) take(ctx context.Context, model string) (*reader, error) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil, errors.New("text recognition was stopped")
	}
	for i, r := range e.idle {
		if r.model == model {
			e.idle = append(e.idle[:i], e.idle[i+1:]...)
			e.mu.Unlock()
			return r, nil
		}
	}
	var old *reader
	if e.alive >= e.cfg.Workers && len(e.idle) > 0 {
		old = e.idle[0]
		e.idle = e.idle[1:]
		e.alive--
	}
	e.alive++
	e.mu.Unlock()
	if old != nil {
		old.e.Close()
	}
	blob, err := os.ReadFile(filepath.Join(e.cfg.Models, filepath.FromSlash(model)+".traineddata"))
	if err == nil {
		var t *tesseract.Engine
		t, err = tesseract.New(ctx, tesseract.Config{Model: blob, Language: filepath.Base(model), Cache: e.compile})
		if err == nil {
			e.log.Info("text recognition started", "model", model)
			return &reader{model: model, e: t}, nil
		}
	}
	e.mu.Lock()
	e.alive--
	e.mu.Unlock()
	return nil, fmt.Errorf("the text recognition model %s can't be loaded: %w", model, err)
}

func (e *Engine) give(r *reader) {
	r.used = time.Now()
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		r.e.Close()
		return
	}
	e.idle = append(e.idle, r)
	e.mu.Unlock()
}

func (e *Engine) drop(r *reader) {
	e.mu.Lock()
	e.alive--
	e.mu.Unlock()
	r.e.Close()
}

// reap stops the engines that read nothing for a while: each holds a
// few hundred megabytes.
func (e *Engine) reap() {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-e.stop:
			return
		case now := <-t.C:
			var old []*reader
			e.mu.Lock()
			keep := e.idle[:0]
			for _, r := range e.idle {
				if now.Sub(r.used) > idleFor {
					old = append(old, r)
					e.alive--
				} else {
					keep = append(keep, r)
				}
			}
			e.idle = keep
			e.mu.Unlock()
			for _, r := range old {
				r.e.Close()
				e.log.Info("text recognition stopped", "model", r.model)
			}
		}
	}
}

// Close stops the engines.
func (e *Engine) Close() error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	e.closed = true
	idle := e.idle
	e.idle = nil
	e.mu.Unlock()
	close(e.stop)
	var errs []error
	for _, r := range idle {
		errs = append(errs, r.e.Close())
	}
	if e.pdfium != nil {
		errs = append(errs, e.pdfium.Close())
	}
	errs = append(errs, e.compile.Close(context.Background()))
	return errors.Join(errs...)
}

// cacheKey names what is read of pages of a PDF with a model.
func cacheKey(data []byte, pages []int, model string) string {
	h := sha256.New()
	h.Write(data)
	fmt.Fprintf(h, "\x00%s\x00%s\x00", version, model)
	for _, p := range pages {
		h.Write([]byte(strconv.Itoa(p) + ","))
	}
	return hex.EncodeToString(h.Sum(nil))
}

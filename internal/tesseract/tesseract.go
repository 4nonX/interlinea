//go:build !js

// Package tesseract runs the Tesseract text recognition engine, built to
// WebAssembly, in wazero: no C compiler and no program to install. It
// reads the text of a picture with a language's model, as hOCR, which
// says where each paragraph, line and word is.
//
// The engine and the Go code that drives it come from gogosseract by Dan
// Lock (Apache License 2.0, see LICENSE and NOTICE.md), changed to work
// with the wazero Interlinea uses.
package tesseract

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"sort"

	"github.com/4nonX/interlinea/internal/tesseract/gen"
	embind "github.com/jerbob92/wazero-emscripten-embind"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/emscripten"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// tesseract-core.wasm is Tesseract with Leptonica, built by gogosseract
// from robertknight/tesseract-wasm: the LSTM engine only.
//
//go:embed tesseract-core.wasm
var engineWASM []byte

// Config is what an Engine is made with.
type Config struct {
	// Model is a traineddata file of tessdata_fast or tessdata_best.
	Model []byte
	// Language is the model's name, such as "deu".
	Language string
	// Variables are Tesseract's settings, such as
	// "tessedit_pageseg_mode"; by default the page is laid out by itself.
	Variables map[string]string
	// Cache keeps the compiled engine for the next Engine; nil compiles
	// it each time (two seconds or so).
	Cache wazero.CompilationCache
}

// An Engine reads pictures in one language. It is not safe for use by
// more than one goroutine at a time.
type Engine struct {
	embind  embind.Engine
	runtime wazero.Runtime
	ocr     *gen.ClassOCREngine
}

// New starts the engine and loads the model.
func New(ctx context.Context, cfg Config) (*Engine, error) {
	if len(cfg.Model) == 0 {
		return nil, errors.New("no model to recognise text with")
	}
	rc := wazero.NewRuntimeConfig()
	if cfg.Cache != nil {
		rc = rc.WithCompilationCache(cfg.Cache)
	}
	e := &Engine{embind: embind.CreateEngine(embind.NewConfig()), runtime: wazero.NewRuntimeWithConfig(ctx, rc)}
	ok := false
	defer func() {
		if !ok {
			e.runtime.Close(context.Background())
		}
	}()
	ctx = e.embind.Attach(ctx)
	if err := e.start(ctx); err != nil {
		return nil, err
	}
	var err error
	if e.ocr, err = gen.NewClassOCREngine(e.embind, ctx); err != nil {
		return nil, fmt.Errorf("starting the text recognition: %w", err)
	}
	model, err := e.view(ctx, cfg.Model)
	if err != nil {
		return nil, err
	}
	defer model.Delete(ctx)
	lang := cfg.Language
	if lang == "" {
		lang = "eng"
	}
	if why, err := e.ocr.LoadModel(ctx, model, lang); err != nil || why != "" {
		return nil, fmt.Errorf("the model %s can't be loaded: %s%w", lang, why, orNil(err))
	}
	vars := cfg.Variables
	if len(vars) == 0 {
		vars = map[string]string{"tessedit_pageseg_mode": "3"} // PSM_AUTO
	}
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if why, err := e.ocr.SetVariable(ctx, k, vars[k]); err != nil || why != "" {
			return nil, fmt.Errorf("the setting %s can't be set: %s%w", k, why, orNil(err))
		}
	}
	ok = true
	return e, nil
}

// orNil puts an error after a reason, or nothing.
func orNil(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(" (%w)", err)
}

// start compiles and starts the engine with the host functions it calls.
func (e *Engine) start(ctx context.Context) error {
	bin, err := aliasExports(engineWASM, map[string]string{
		"emscripten_stack_get_current": "stackSave",
		"_emscripten_stack_restore":    "stackRestore",
	})
	if err != nil {
		return err
	}
	compiled, err := e.runtime.CompileModule(ctx, bin)
	if err != nil {
		return fmt.Errorf("compiling the text recognition: %w", err)
	}
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, e.runtime); err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	env := e.runtime.NewHostModuleBuilder("env")
	exporter, err := emscripten.NewFunctionExporterForModule(compiled)
	if err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	exporter.ExportFunctions(env)
	if err := e.embind.NewFunctionExporterForModule(compiled).ExportFunctions(env); err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	// The engine was built without a file system, yet Emscripten keeps
	// these imports. The engine does not call them while it reads a
	// picture; if it did, it is told they are not there (ENOSYS).
	const enosys = -52
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32) int32 { return 0 }).Export("system")
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32, int32) int32 { return enosys }).Export("__syscall_getcwd")
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32, int32, int32) int32 { return enosys }).Export("__syscall_unlinkat")
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32) int32 { return enosys }).Export("__syscall_rmdir")
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32, int32, int32) int32 { return enosys }).Export("__syscall_getdents64")
	env.NewFunctionBuilder().WithFunc(func(context.Context, api.Module, int32, int32, int32, int32) int32 { return enosys }).Export("__syscall_readlinkat")
	if _, err := env.Instantiate(ctx); err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	if _, err := e.runtime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().
		WithStdout(io.Discard).WithStderr(io.Discard).WithStartFunctions("_initialize")); err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	if err := gen.Attach(e.embind); err != nil {
		return fmt.Errorf("starting the text recognition: %w", err)
	}
	return nil
}

// view copies bytes into the engine's memory.
func (e *Engine) view(ctx context.Context, data []byte) (*gen.ClassByteView, error) {
	if len(data) == 0 || int64(len(data)) > 1<<31 {
		return nil, errors.New("nothing to read, or too much")
	}
	v, err := gen.NewClassByteView(e.embind, ctx, uint32(len(data)))
	if err != nil {
		return nil, fmt.Errorf("making room for %d bytes: %w", len(data), err)
	}
	if oom, err := v.OOM(ctx); err != nil || oom {
		v.Delete(ctx)
		return nil, errors.New("the text recognition is out of memory")
	}
	raw, err := v.Data(ctx)
	if err != nil {
		v.Delete(ctx)
		return nil, fmt.Errorf("making room for %d bytes: %w", len(data), err)
	}
	mem, ok := raw.([]byte)
	if !ok || len(mem) != len(data) {
		v.Delete(ctx)
		return nil, fmt.Errorf("making room for %d bytes: got %T", len(data), raw)
	}
	copy(mem, data)
	return v, nil
}

// HOCR reads a picture (PNG, JPEG, BMP, TIFF or PNM) and returns its text
// as hOCR.
func (e *Engine) HOCR(ctx context.Context, picture []byte) (string, error) {
	ctx = e.embind.Attach(ctx)
	if err := e.ocr.ClearImage(ctx); err != nil {
		return "", fmt.Errorf("clearing the last picture: %w", err)
	}
	img, err := e.view(ctx, picture)
	if err != nil {
		return "", err
	}
	why, err := e.ocr.LoadImage(ctx, img, false)
	img.Delete(ctx)
	if err != nil || why != "" {
		return "", fmt.Errorf("the picture can't be read: %s%w", why, orNil(err))
	}
	out, err := e.ocr.GetHOCR(ctx, func(int32) {})
	if err != nil {
		return "", fmt.Errorf("recognising the text: %w", err)
	}
	if err := e.ocr.ClearImage(ctx); err != nil {
		return "", fmt.Errorf("clearing the picture: %w", err)
	}
	return out, nil
}

// Close stops the engine and frees its memory.
func (e *Engine) Close() error {
	ctx := e.embind.Attach(context.Background())
	var errs []error
	if e.ocr != nil {
		errs = append(errs, e.ocr.Delete(ctx))
	}
	errs = append(errs, e.runtime.Close(ctx))
	return errors.Join(errs...)
}

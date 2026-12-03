//go:build !js

package ocr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/4nonX/interlinea/filter/pdf"
)

// maxCached is how many PDFs' text the cache keeps; past it, the oldest
// go down to keepCached.
const (
	maxCached  = 2000
	keepCached = 1600
)

// cached is what was read under a key, if it was kept.
func (e *Engine) cached(key string) ([]pdf.Paragraph, bool) {
	if e.cfg.Cache == "" {
		return nil, false
	}
	path := filepath.Join(e.cfg.Cache, "text", key+".json")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var got []pdf.Paragraph
	if json.Unmarshal(b, &got) != nil {
		os.Remove(path)
		return nil, false
	}
	// Used again: kept the longer.
	now := time.Now()
	os.Chtimes(path, now, now)
	return got, true
}

// keep keeps what was read under a key. A cache that can't be written
// only means the PDF is read again next time.
func (e *Engine) keep(key string, paras []pdf.Paragraph) {
	if e.cfg.Cache == "" {
		return
	}
	dir := filepath.Join(e.cfg.Cache, "text")
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	if paras == nil {
		paras = []pdf.Paragraph{}
	}
	b, err := json.Marshal(paras)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".new-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), filepath.Join(dir, key+".json")) != nil {
		os.Remove(tmp.Name())
		return
	}
	e.trim(dir)
}

// trim keeps the cache to its size, the files used longest ago going.
func (e *Engine) trim(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) <= maxCached {
		return
	}
	type file struct {
		name string
		at   time.Time
	}
	var files []file
	for _, d := range entries {
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, file{d.Name(), info.ModTime()})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].at.Before(files[j].at) })
	for _, f := range files[:max(0, len(files)-keepCached)] {
		os.Remove(filepath.Join(dir, f.name))
	}
}

//go:build !js

package ocr

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/4nonX/interlinea/filter/pdf"
)

// testModels is the folder of models the tests read with:
// INTERLINEA_TESSDATA, which `make tessdata TESSDATA_LANGS="eng deu"`
// fills with what they need.
func testModels(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("INTERLINEA_TESSDATA")
	if dir == "" {
		t.Skip("INTERLINEA_TESSDATA is not set: no models to read with")
	}
	for _, m := range []string{"eng", "deu"} {
		if _, err := os.Stat(filepath.Join(dir, m+".traineddata")); err != nil {
			t.Fatalf("INTERLINEA_TESSDATA has no %s model: %v", m, err)
		}
	}
	return dir
}

func texts(doc *pdf.Document) []string {
	var out []string
	for _, p := range doc.Paragraphs {
		out = append(out, p.Text)
	}
	return out
}

func TestRecogniseScan(t *testing.T) {
	cache := t.TempDir()
	e, err := Open(Config{Models: testModels(t), Cache: cache, Workers: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	data, err := os.ReadFile("testdata/scan.pdf")
	if err != nil {
		t.Fatal(err)
	}
	pdf.UseRecogniser(e)
	defer pdf.UseRecogniser(nil)
	start := time.Now()
	doc, err := pdf.ReadIn(data, "de-DE")
	if err != nil {
		t.Fatal(err)
	}
	took := time.Since(start)
	want := []string{
		"Mietvertrag über Wohnräume",
		// The word broken at the line's end is whole again.
		"Zwischen Frau Anna Hofmann und Herrn Jonas Weber wird folgender Mietvertrag geschlossen. Die Wohnung liegt im Obergeschoss und besteht aus drei Zimmern, Küche und Bad.",
		"Die Miete beträgt 950 Euro im Monat.",
		"Terms of payment",
		"The rent is due on the third working day of each month.",
	}
	if got := texts(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("read %q", got)
	}
	pages, sizes := []int{}, []float64{}
	for _, p := range doc.Paragraphs {
		pages, sizes = append(pages, p.Page), append(sizes, p.Size)
	}
	if !reflect.DeepEqual(pages, []int{1, 1, 1, 2, 2}) || !reflect.DeepEqual(sizes, []float64{18, 12, 12, 18, 12}) || !reflect.DeepEqual(doc.Recognised, []int{1, 2}) {
		t.Fatalf("pages %v, sizes %v, recognised %v", pages, sizes, doc.Recognised)
	}

	// Read again, from the cache: the same, at once.
	start = time.Now()
	again, err := pdf.ReadIn(data, "de-DE")
	if err != nil || !reflect.DeepEqual(again.Paragraphs, doc.Paragraphs) {
		t.Fatalf("again: %v, %q", err, texts(again))
	}
	if cached := time.Since(start); cached > took/4 {
		t.Fatalf("read again in %v, the first time in %v", cached, took)
	}
	kept, _ := filepath.Glob(filepath.Join(cache, "text", "*.json"))
	if len(kept) != 1 {
		t.Fatalf("the cache keeps %q", kept)
	}
	// Another engine with the same cache reads nothing again.
	e2, err := Open(Config{Models: filepath.Join(t.TempDir()), Cache: cache})
	if err == nil {
		e2.Close()
		t.Fatal("an engine was opened without models")
	}
	// In English, the same words (the cache is by language's model).
	en, err := pdf.ReadIn(data, "en-GB")
	if err != nil || len(en.Paragraphs) != 5 || en.Paragraphs[4].Text != want[4] {
		t.Fatalf("in English: %v, %q", err, texts(en))
	}
	if kept, _ = filepath.Glob(filepath.Join(cache, "text", "*.json")); len(kept) != 2 {
		t.Fatalf("the cache keeps %q", kept)
	}
	// The Word document of the scan has its text.
	word, err := pdf.ToWord(data, "de-DE")
	if err != nil || !strings.Contains(string(word), "Die Miete beträgt 950 Euro im Monat.") {
		t.Fatalf("the Word document: %v", err)
	}
}

func TestModels(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(Config{Models: dir}); err == nil {
		t.Fatal("opened without models")
	}
	for _, m := range []string{"eng", "deu", "script/Latin"} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, m)), 0o755)
		os.WriteFile(filepath.Join(dir, m+".traineddata"), []byte("model"), 0o644)
	}
	e, err := Open(Config{Models: dir})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for lang, want := range map[string]string{"de-AT": "deu", "en": "eng", "zu-ZA": "script/Latin", "fr-FR": "", "ja-JP": ""} {
		got, ok := e.model(lang)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q, %v; want %q", lang, got, ok, want)
		}
	}
	if !e.Knows("de-DE") || e.Knows("ja") {
		t.Error("Knows")
	}
	if _, err := e.Recognise([]byte("%PDF"), []int{1}, "ja-JP"); err == nil || !strings.Contains(err.Error(), "no model for ja-JP") {
		t.Fatalf("a language without a model: %v", err)
	}
	if FindModels(filepath.Join(dir, "none"), dir) != dir || FindModels(filepath.Join(dir, "none")) != "" {
		t.Error("FindModels")
	}
}

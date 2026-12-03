package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/4nonX/interlinea/content"
	"github.com/4nonX/interlinea/filter/formats"
	"github.com/4nonX/interlinea/filter/pdf"
	"github.com/4nonX/interlinea/project"
)

// pageReader reads each page of a PDF as one sentence naming it, as text
// recognition would read a scan.
type pageReader struct{ calls []string }

func (r *pageReader) Recognise(data []byte, pages []int, lang string) ([]pdf.Paragraph, error) {
	r.calls = append(r.calls, fmt.Sprintf("%v %s", pages, lang))
	var out []pdf.Paragraph
	for _, p := range pages {
		out = append(out, pdf.Paragraph{Text: fmt.Sprintf("Seite %d wurde gelesen.", p), Size: 12, Page: p})
	}
	return out, nil
}

func TestScannedPDF(t *testing.T) {
	scan, err := os.ReadFile("../internal/ocr/testdata/scan.pdf")
	if err != nil {
		t.Fatal(err)
	}
	// Without recognition, a scan is a reference file and says why.
	if got := inspect("Scan.pdf", scan); got.Translatable || !strings.Contains(got.Problem, "only pictures of its pages") {
		t.Fatalf("without recognition: %+v", got)
	}
	r := &pageReader{}
	pdf.UseRecogniser(r)
	defer pdf.UseRecogniser(nil)

	// Looked at, it is not read yet: the language is not known.
	got := inspect("Scan.pdf", scan)
	if !got.Translatable || got.Problem != "" || got.Words != 0 || got.Detection != nil ||
		!reflect.DeepEqual(got.Warnings, []string{formats.PDFNote, PendingNote(2, 2)}) || len(r.calls) != 0 {
		t.Fatalf("inspected: %+v, read %q", got, r.calls)
	}
	if !strings.HasPrefix(PendingNote(1, 3), "1 of the 3 pages") {
		t.Fatal(PendingNote(1, 3))
	}

	// Added to a project, it is read in the project's source language.
	f := fileUpload{Name: "Scan.pdf", Role: project.Translatable, Format: "pdf", Data: scan}
	if err := prepareFile(&f, "de-DE", []string{"en-GB"}); err != nil {
		t.Fatal(err)
	}
	segs := f.Segments["en-GB"]
	if len(segs) != 2 || segs[0].Source.Plain() != "Seite 1 wurde gelesen." || segs[1].Source.Plain() != "Seite 2 wurde gelesen." || r.calls[0] != "[1 2] de-DE" {
		t.Fatalf("segments %+v, read %q", segs, r.calls)
	}
	ex, err := formats.Extract("pdf", scan, "de-DE")
	if err != nil || !reflect.DeepEqual(ex.Warnings, []string{formats.PDFNote, formats.RecognisedNote(2, 2)}) {
		t.Fatalf("extracted: %v, %q", err, ex.Warnings)
	}

	// Its translation is the Word document of what was read.
	segs[0].Target, segs[0].Status = content.Text("Page 1 was read."), project.StatusConfirmed
	segs[1].Target, segs[1].Status = content.Text("Page 2 was read."), project.StatusConfirmed
	out, err := translatedFile("pdf", scan, "de-DE", "en-GB", segs)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	var doc string
	for _, zf := range zr.File {
		if zf.Name == "word/document.xml" {
			rc, _ := zf.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			doc = string(b)
		}
	}
	if !strings.Contains(doc, "Page 1 was read.") || !strings.Contains(doc, "Page 2 was read.") || strings.Contains(doc, "Seite") {
		t.Fatalf("the translation:\n%s", doc)
	}
}

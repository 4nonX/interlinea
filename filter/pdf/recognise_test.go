package pdf

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// fakeReader reads each page it is given as one paragraph naming the
// page and the language, and remembers what it was asked.
type fakeReader struct {
	pages []int
	lang  string
	none  bool
	fail  error
}

func (f *fakeReader) Recognise(data []byte, pages []int, lang string) ([]Paragraph, error) {
	f.pages, f.lang = append([]int(nil), pages...), lang
	if f.fail != nil {
		return nil, f.fail
	}
	if f.none {
		return nil, nil
	}
	var out []Paragraph
	for _, p := range pages {
		out = append(out, Paragraph{Text: "  Read  on page " + string(rune('0'+p)) + " in " + lang + "\x01", Size: 11, Page: p})
	}
	return out, nil
}

func using(t *testing.T, r Recogniser) {
	t.Helper()
	UseRecogniser(r)
	t.Cleanup(func() { UseRecogniser(nil) })
}

// scan is a page drawn as one picture over all of it, as a scanner
// writes it; logo is a page with a small picture and nothing else.
const (
	scanPage = "q 595 0 0 842 0 0 cm /Im1 Do Q"
	logoPage = "q 60 0 0 40 50 760 cm /Im1 Do Q"
	textPage = "BT /F1 12 Tf 72 700 Td (A page of text.) Tj ET"
	inline   = "q 595 0 0 842 0 0 cm BI /W 1 /H 1 /CS /G /BPC 8 ID \xff EI Q"
)

func pagesOf(contents ...string) []byte {
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", ""}
	kids := []string{}
	for _, c := range contents {
		n := len(objects) + 1
		kids = append(kids, itoa(n)+" 0 R")
		objects = append(objects, "<< /Type /Page /Parent 2 0 R /Contents "+itoa(n+1)+" 0 R >>", content(c))
	}
	img := len(objects) + 1
	objects = append(objects, "<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n\xff\nendstream")
	font := len(objects) + 1
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	objects[1] = "<< /Type /Pages /Kids [" + strings.Join(kids, " ") + "] /Count " + itoa(len(kids)) +
		" /MediaBox [0 0 595 842] /Resources << /XObject << /Im1 " + itoa(img) + " 0 R >> /Font << /F1 " + itoa(font) + " 0 R >> >> >>"
	return build(objects...)
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

func TestPicturesFound(t *testing.T) {
	data := pagesOf(textPage, scanPage, logoPage, "", inline)
	doc, pictures, err := readText(data)
	if err != nil {
		t.Fatal(err)
	}
	// The logo and the empty page are not pictures of text.
	if !reflect.DeepEqual(pictures, []int{2, 5}) || doc.Pages != 5 {
		t.Fatalf("pictures %v of %d pages", pictures, doc.Pages)
	}
}

func TestReadInRecognises(t *testing.T) {
	data := pagesOf(textPage, scanPage, logoPage, scanPage)
	// Without a recogniser, the text there is, and nothing else.
	doc, err := ReadIn(data, "de-DE")
	if err != nil || len(doc.Paragraphs) != 1 || doc.Recognised != nil {
		t.Fatalf("without recognition: %+v, %v", doc, err)
	}
	f := &fakeReader{}
	using(t, f)
	if !Recognises() {
		t.Fatal("Recognises is false with a recogniser")
	}
	doc, err = ReadIn(data, "de-DE")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.pages, []int{2, 4}) || f.lang != "de-DE" {
		t.Fatalf("asked for %v in %q", f.pages, f.lang)
	}
	var got []string
	for _, p := range doc.Paragraphs {
		got = append(got, itoa(p.Page)+": "+p.Text)
	}
	want := []string{"1: A page of text.", "2: Read on page 2 in de-DE", "4: Read on page 4 in de-DE"}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(doc.Recognised, []int{2, 4}) {
		t.Fatalf("got %q, recognised %v", got, doc.Recognised)
	}
	// Read itself never recognises.
	if doc, err := Read(data); err != nil || len(doc.Paragraphs) != 1 {
		t.Fatalf("Read: %+v, %v", doc, err)
	}
}

func TestReadInScan(t *testing.T) {
	data := pagesOf(scanPage, scanPage)
	if _, err := ReadIn(data, "en"); !errors.Is(err, ErrNoText) {
		t.Fatalf("a scan without recognition: %v", err)
	}
	f := &fakeReader{}
	using(t, f)
	word, err := ToWord(data, "fr-FR")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(word), "Read on page 2 in fr-FR") || !strings.Contains(string(word), "<w:pageBreakBefore/>") {
		t.Fatalf("the Word document: %s", word)
	}
	// No words found in the pictures.
	f.none = true
	if _, err := ReadIn(data, "fr-FR"); !errors.Is(err, ErrNoWords) {
		t.Fatalf("no words: %v", err)
	}
	// A recogniser's error is the reading's.
	f.none, f.fail = false, errors.New("no model for Klingon")
	if _, err := ReadIn(data, "tlh"); err == nil || err.Error() != "no model for Klingon" {
		t.Fatalf("a failure: %v", err)
	}
	// A protected file is not recognised.
	f.fail, f.pages = nil, nil
	if _, err := ReadIn(read(t, "protected.pdf"), "en"); !errors.Is(err, ErrEncrypted) || f.pages != nil {
		t.Fatalf("a protected file: %v, asked for %v", err, f.pages)
	}
	// A page with a drawing and no picture is not read as one.
	if _, err := ReadIn(read(t, "picture.pdf"), "en"); !errors.Is(err, ErrNoText) || f.pages != nil {
		t.Fatalf("picture.pdf: %v, asked for %v", err, f.pages)
	}
}

func TestReadInUnreadable(t *testing.T) {
	// A font with no map to text, whose codes say nothing: every page is
	// read as a picture, and what the fonts gave is dropped.
	page := "BT /F1 12 Tf 72 700 Td <0102030405060708> Tj ET"
	data := build(
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 5 0 R] /Count 2 /MediaBox [0 0 595 842] /Resources << /Font << /F1 6 0 R >> >> >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		content(page),
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		"<< /Type /Font /Subtype /Type0 /BaseFont /XYZ+Unknown /Encoding /Identity-H /DescendantFonts [<< /Type /Font /Subtype /CIDFontType2 >>] >>",
	)
	if _, err := ReadIn(data, "en"); !errors.Is(err, ErrUnreadable) {
		t.Fatalf("the fixture is read: %v", err)
	}
	f := &fakeReader{}
	using(t, f)
	doc, err := ReadIn(data, "en")
	if err != nil || !reflect.DeepEqual(f.pages, []int{1, 2}) || len(doc.Paragraphs) != 2 || doc.Paragraphs[0].Text != "Read on page 1 in en" {
		t.Fatalf("unreadable fonts: %+v, %v, asked for %v", doc, err, f.pages)
	}
}

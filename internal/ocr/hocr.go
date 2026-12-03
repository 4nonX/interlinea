package ocr

import (
	"encoding/xml"
	"errors"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/4nonX/interlinea/filter/pdf"
)

// line is a line of words and the height of its letters, in pixels.
type line struct {
	words []string
	size  float64
}

// paragraphs reads Tesseract's hOCR of a page drawn at dpi into its
// paragraphs: each paragraph's lines joined, a word broken at a line's
// end made whole, and its size from the height of its lines.
func paragraphs(hocr string, page int, dpi float64) ([]pdf.Paragraph, error) {
	d := xml.NewDecoder(strings.NewReader(hocr))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.AutoClose = xml.HTMLAutoClose
	var (
		out   []pdf.Paragraph
		lines []line
		cur   *line
		word  *strings.Builder
		// kinds is what each open element is: 'p' a paragraph, 'l' a
		// line, 'w' a word, 0 anything else.
		kinds []byte
	)
	finish := func() {
		if p, ok := joinLines(lines, page, dpi); ok {
			out = append(out, p)
		}
		lines = nil
	}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errors.New("the recognised text can't be read: " + err.Error())
		}
		switch t := tok.(type) {
		case xml.StartElement:
			class, title := attr(t, "class"), attr(t, "title")
			kind := byte(0)
			switch {
			case hasClass(class, "ocr_par"):
				kind = 'p'
				finish()
			case hasClass(class, "ocr_line", "ocr_caption", "ocr_textfloat", "ocr_header"):
				kind = 'l'
				cur = &line{size: titleNumber(title, "x_size")}
			case hasClass(class, "ocrx_word") && cur != nil:
				kind = 'w'
				word = &strings.Builder{}
			}
			kinds = append(kinds, kind)
		case xml.CharData:
			if word != nil {
				word.Write(t)
			}
		case xml.EndElement:
			if len(kinds) == 0 {
				continue
			}
			kind := kinds[len(kinds)-1]
			kinds = kinds[:len(kinds)-1]
			switch kind {
			case 'w':
				if w := strings.TrimSpace(word.String()); w != "" && cur != nil {
					cur.words = append(cur.words, w)
				}
				word = nil
			case 'l':
				if cur != nil && len(cur.words) > 0 {
					lines = append(lines, *cur)
				}
				cur = nil
			case 'p':
				finish()
			}
		}
	}
	finish()
	return out, nil
}

func attr(t xml.StartElement, name string) string {
	for _, a := range t.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func hasClass(class string, names ...string) bool {
	for _, c := range strings.Fields(class) {
		for _, n := range names {
			if c == n {
				return true
			}
		}
	}
	return false
}

// titleNumber reads a number from an hOCR title, such as x_size in
// "bbox 1 2 3 4; x_size 41.5; x_descenders 9".
func titleNumber(title, key string) float64 {
	for _, part := range strings.Split(title, ";") {
		f := strings.Fields(part)
		if len(f) >= 2 && f[0] == key {
			if n, err := strconv.ParseFloat(f[1], 64); err == nil && n > 0 && !math.IsInf(n, 0) {
				return n
			}
		}
	}
	return 0
}

// keepHyphen are the words after which a hyphen at a line's end is kept
// with a space after it: "Miet- und Kaufverträge".
var keepHyphen = map[string]bool{
	"und": true, "oder": true, "bzw.": true, "sowie": true, "bis": true,
	"and": true, "or": true, "to": true, "et": true, "ou": true, "y": true, "o": true, "e": true, "en": true, "of": true,
}

// joinLines makes a paragraph of lines.
func joinLines(lines []line, page int, dpi float64) (pdf.Paragraph, bool) {
	if len(lines) == 0 {
		return pdf.Paragraph{}, false
	}
	var b strings.Builder
	var sizes []float64
	for i, l := range lines {
		text := strings.Join(l.words, " ")
		if l.size > 0 {
			sizes = append(sizes, l.size)
		}
		if i > 0 {
			prev := b.String()
			first := l.words[0]
			if broken(prev, first) {
				// The word goes on: the hyphen was the line's.
				b.Reset()
				b.WriteString(strings.TrimRight(prev[:len(prev)-len(lastRune(prev))], " "))
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteString(text)
	}
	p := pdf.Paragraph{Text: b.String(), Page: page}
	if len(sizes) > 0 && dpi > 0 {
		sort.Float64s(sizes)
		// The height of a line's letters in points, to half a point.
		p.Size = math.Round(sizes[len(sizes)/2]*72/dpi*2) / 2
	}
	return p, true
}

// broken reports whether a line that ends so has its last word go on in
// the next line, which starts with first.
func broken(text, first string) bool {
	last := lastRune(text)
	if last != "-" && last != "­" && last != "¬" {
		return false
	}
	before, _ := utf8.DecodeLastRuneInString(text[:len(text)-len(last)])
	start, _ := utf8.DecodeRuneInString(first)
	if !unicode.IsLetter(before) || !unicode.IsLower(start) {
		return false
	}
	return !keepHyphen[strings.ToLower(strings.TrimRight(first, ",;:"))]
}

func lastRune(s string) string {
	_, n := utf8.DecodeLastRuneInString(s)
	return s[len(s)-n:]
}

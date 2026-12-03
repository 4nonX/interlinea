// Package formats names the file formats Interlinea reads and sends a
// document to the filter of its format.
package formats

import (
	"fmt"
	"path"
	"strings"

	"github.com/4nonX/interlinea/filter"
	"github.com/4nonX/interlinea/filter/docx"
	"github.com/4nonX/interlinea/filter/ebustl"
	"github.com/4nonX/interlinea/filter/html"
	"github.com/4nonX/interlinea/filter/idml"
	"github.com/4nonX/interlinea/filter/markdown"
	"github.com/4nonX/interlinea/filter/pdf"
	"github.com/4nonX/interlinea/filter/plaintext"
	"github.com/4nonX/interlinea/filter/pptx"
	"github.com/4nonX/interlinea/filter/scc"
	"github.com/4nonX/interlinea/filter/textfmt"
	"github.com/4nonX/interlinea/filter/ttml"
	"github.com/4nonX/interlinea/filter/xliff"
	"github.com/4nonX/interlinea/filter/xlsx"
	"github.com/4nonX/interlinea/filter/xmlfmt"
	"github.com/4nonX/interlinea/i18n"
)

// The formats, by the names stored with a project's files.
const (
	Word       = "docx"
	PowerPoint = "pptx"
	Excel      = "xlsx"
	HTML       = "html"
	InDesign   = "idml"
	// The formats of package textfmt, xmlfmt and markdown: the strings of
	// software, subtitles, XML, OpenDocument and Markdown.
	Properties = textfmt.Properties
	JSON       = textfmt.JSON
	YAML       = textfmt.YAML
	PO         = textfmt.PO
	RESX       = textfmt.RESX
	SubRip     = textfmt.SRT
	WebVTT     = textfmt.VTT
	YouTube    = textfmt.SBV
	SubStation = textfmt.ASS
	MicroDVD   = textfmt.MicroDVD
	// TimedText is TTML, DFXP and iTT; an XML file that is Timed Text is
	// read as such too.
	TimedText = ttml.Format
	// EBUSTL is EBU STL, the binary subtitles of broadcasters.
	EBUSTL = ebustl.Format
	// SCC is Scenarist closed captions (CEA-608).
	SCC        = scc.Format
	XML        = xmlfmt.XML
	OpenText   = xmlfmt.Text
	OpenSheet  = xmlfmt.Spreadsheet
	OpenSlides = xmlfmt.Presentation
	Markdown   = markdown.Format
	// XLIFF is a bilingual file: XLIFF 1.2 and 2.0, Trados SDLXLIFF, memoQ
	// MQXLIFF, and the other bilingual files package xliff reads, the
	// tables for review in Word among them (a Trados review document, a
	// memoQ two-column RTF or DOCX, a Déjà Vu RTF external view).
	// MemoQArchive is a memoQ XLIFF in its archive (.mqxlz).
	XLIFF        = "xliff"
	MemoQArchive = "mqxlz"
	// TradosPackage and MemoQPackage are packages of bilingual files.
	TradosPackage = "sdlppx"
	MemoQPackage  = "mqout"
	// Text is plain text.
	Text = "txt"
	// PDF is a PDF whose text is read into a Word document. The
	// translation is that Word document: see TranslatedExt.
	PDF = "pdf"
)

var byExtension = map[string]string{
	".docx": Word, ".docm": Word,
	".pptx": PowerPoint, ".pptm": PowerPoint, ".ppsx": PowerPoint,
	".xlsx": Excel, ".xlsm": Excel,
	".html": HTML, ".htm": HTML, ".xhtml": HTML,
	".idml":       InDesign,
	".properties": Properties,
	".json":       JSON,
	".yaml":       YAML, ".yml": YAML,
	".po": PO, ".pot": PO,
	".resx": RESX,
	".srt":  SubRip,
	".vtt":  WebVTT,
	".sbv":  YouTube,
	".ass":  SubStation, ".ssa": SubStation,
	".sub":  MicroDVD,
	".ttml": TimedText, ".dfxp": TimedText, ".itt": TimedText,
	".stl": EBUSTL,
	".scc": SCC,
	".xml": XML,
	".odt": OpenText,
	".ods": OpenSheet,
	".odp": OpenSlides,
	".md":  Markdown, ".markdown": Markdown,
	".xlf": XLIFF, ".xliff": XLIFF, ".sdlxliff": XLIFF, ".mqxliff": XLIFF, ".mxliff": XLIFF, ".txlf": XLIFF,
	".txml": XLIFF, ".ttx": XLIFF, ".rtf": XLIFF,
	".mqxlz":  MemoQArchive,
	".sdlppx": TradosPackage,
	".mqout":  MemoQPackage,
	".pdf":    PDF,
}

// Of is the format of a file by its name; Text for any other name.
func Of(name string) string {
	if f, ok := byExtension[strings.ToLower(path.Ext(name))]; ok {
		return f
	}
	return Text
}

// OfFile is the format of a file by its name and, where the name leaves
// it open, by its content: a Word document that is a bilingual table for
// review (Trados, memoQ) is a bilingual file.
func OfFile(name string, data []byte) string {
	f := Of(name)
	if f == Word && xliff.IsReviewDOCX(data) {
		return XLIFF
	}
	return f
}

// textNames are the endings of files read as plain text.
var textNames = map[string]bool{".txt": true, ".csv": true, ".tsv": true}

// TextName reports whether a file is plain text by its name. Of says
// Text for any name it does not know; this tells a text file from a file
// of some other kind.
func TextName(name string) bool {
	return textNames[strings.ToLower(path.Ext(name))]
}

// Document reports whether the format is a document in one language that
// a filter cuts into units: Word, PowerPoint, Excel, a web page, InDesign,
// OpenDocument, XML, Markdown, plain text, PDF, and the strings of software
// and subtitles.
func Document(format string) bool {
	switch format {
	case Word, PowerPoint, Excel, HTML, InDesign, Markdown, Text, PDF, TimedText, EBUSTL, SCC:
		return true
	}
	return textfmt.Is(format) || xmlfmt.Is(format)
}

// Package reports whether the format is a package of bilingual files.
func Package(format string) bool {
	return format == TradosPackage || format == MemoQPackage
}

// Name is the format as people call it.
func Name(format string) string {
	switch format {
	case Word:
		return i18n.N("Word document")
	case PowerPoint:
		return i18n.N("PowerPoint presentation")
	case Excel:
		return i18n.N("Excel workbook")
	case HTML:
		return i18n.N("web page")
	case InDesign:
		return i18n.N("InDesign document (IDML)")
	case Properties:
		return i18n.N("properties file")
	case JSON:
		return i18n.N("JSON file")
	case YAML:
		return i18n.N("YAML file")
	case PO:
		return i18n.N("PO file")
	case RESX:
		return i18n.N("RESX file")
	case SubRip, WebVTT, YouTube, SubStation, MicroDVD, TimedText, EBUSTL, SCC:
		return i18n.N("subtitle file")
	case XML:
		return i18n.N("XML file")
	case OpenText:
		return i18n.N("OpenDocument text")
	case OpenSheet:
		return i18n.N("OpenDocument spreadsheet")
	case OpenSlides:
		return i18n.N("OpenDocument presentation")
	case Markdown:
		return i18n.N("Markdown file")
	case XLIFF:
		return i18n.N("bilingual file")
	case MemoQArchive:
		return i18n.N("MQXLIFF archive")
	case TradosPackage:
		return i18n.N("project package")
	case MemoQPackage:
		return i18n.N("handoff package")
	case Text:
		return i18n.N("text file")
	case PDF:
		return i18n.N("PDF document")
	}
	return format
}

// PDFNote says what becomes of a PDF, with every PDF that is read.
// It is shown in the apps, which name formats by their file endings.
const PDFNote = "The text of a PDF is read into a DOCX document: its paragraphs in reading order, without the layout of the pages, and without pictures. The translation is saved as that DOCX document."

// RecognisedNote says that the text of pages of a PDF was recognised in
// pictures of them, which can have mistakes.
func RecognisedNote(pages, of int) string {
	if pages == of {
		return "The pages of this PDF are pictures: their text was recognised (OCR). Recognised text can have mistakes, so compare it with the PDF."
	}
	return fmt.Sprintf("%d of the %d pages of this PDF are pictures: their text was recognised (OCR). Recognised text can have mistakes, so compare it with the PDF.", pages, of)
}

// TranslatedExt is the ending of a file's translation, where it is not
// the file's own: a PDF's text is read into a Word document, and that is
// what is written. Empty for every other format.
func TranslatedExt(format string) string {
	if format == PDF {
		return ".docx"
	}
	return ""
}

// Extract returns the translatable units of a document. lang is the
// source language; it selects the sentence rules.
func Extract(format string, data []byte, lang string) (*filter.Extraction, error) {
	switch format {
	case Word:
		return docx.Extract(data, lang, docx.Options{})
	case PowerPoint:
		return pptx.Extract(data, lang)
	case Excel:
		return xlsx.Extract(data, lang)
	case HTML:
		return html.Extract(data, lang)
	case InDesign:
		return idml.Extract(data, lang)
	case Markdown:
		return markdown.Extract(data, lang)
	case Text:
		return plaintext.Extract(data, lang)
	case TimedText:
		return ttml.Extract(data, lang)
	case EBUSTL:
		return ebustl.Extract(data, lang)
	case SCC:
		return scc.Extract(data, lang)
	case XML:
		if ttml.IsTTML(data) {
			return ttml.Extract(data, lang)
		}
	case PDF:
		word, doc, err := pdf.Convert(data, lang)
		if err != nil {
			return nil, err
		}
		ex, err := docx.Extract(word, lang, docx.Options{})
		if err == nil {
			ex.Warnings = append(ex.Warnings, PDFNote)
			if n := len(doc.Recognised); n > 0 {
				ex.Warnings = append(ex.Warnings, RecognisedNote(n, doc.Pages))
			}
		}
		return ex, err
	}
	switch {
	case textfmt.Is(format):
		return textfmt.Extract(format, data, lang)
	case xmlfmt.Is(format):
		return xmlfmt.Extract(format, data, lang)
	}
	return nil, fmt.Errorf("formats: %q is not a document format", format)
}

// Merge returns the document with its units replaced by their
// translations. lang must be the language used for Extract.
func Merge(format string, data []byte, lang, targetLang string, tr filter.Translations) ([]byte, error) {
	switch format {
	case Word:
		return docx.Merge(data, lang, targetLang, tr, docx.Options{})
	case PowerPoint:
		return pptx.Merge(data, lang, targetLang, tr)
	case Excel:
		return xlsx.Merge(data, lang, targetLang, tr)
	case HTML:
		return html.Merge(data, lang, targetLang, tr)
	case InDesign:
		return idml.Merge(data, lang, targetLang, tr)
	case Markdown:
		return markdown.Merge(data, lang, targetLang, tr)
	case Text:
		return plaintext.Merge(data, lang, tr)
	case TimedText:
		return ttml.Merge(data, lang, targetLang, tr)
	case EBUSTL:
		return ebustl.Merge(data, lang, targetLang, tr)
	case SCC:
		return scc.Merge(data, lang, targetLang, tr)
	case XML:
		if ttml.IsTTML(data) {
			return ttml.Merge(data, lang, targetLang, tr)
		}
	case PDF:
		// The translation of a PDF is the Word document its text was
		// read into.
		word, err := pdf.ToWord(data, lang)
		if err != nil {
			return nil, err
		}
		return docx.Merge(word, lang, targetLang, tr, docx.Options{})
	}
	switch {
	case textfmt.Is(format):
		return textfmt.Merge(format, data, lang, targetLang, tr)
	case xmlfmt.Is(format):
		return xmlfmt.Merge(format, data, lang, targetLang, tr)
	}
	return nil, fmt.Errorf("formats: %q is not a document format", format)
}

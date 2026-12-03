package ocr

import (
	"reflect"
	"testing"

	"github.com/4nonX/interlinea/filter/pdf"
)

func TestParagraphs(t *testing.T) {
	const hocr = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd">
<html xmlns="http://www.w3.org/1999/xhtml" xml:lang="en" lang="en"><head><title></title></head><body>
<div class='ocr_page' id='page_1' title='image ""; bbox 0 0 2480 3508; ppageno 0'>
 <div class='ocr_carea' id='block_1_1' title="bbox 300 300 2000 600">
  <p class='ocr_par' id='par_1_1' lang='deu' title="bbox 300 300 2000 600">
   <span class='ocr_line' id='line_1_1' title="bbox 300 300 2000 350; baseline 0 -10; x_size 50; x_descenders 10; x_ascenders 12">
    <span class='ocrx_word' id='word_1_1' title='bbox 300 300 500 350; x_wconf 96'>Miet-</span>
    <span class='ocrx_word' id='word_1_2' title='bbox 520 300 700 350; x_wconf 96'>und</span>
    <span class='ocrx_word' id='word_1_3' title='bbox 720 300 900 350; x_wconf 96'>Kauf-</span>
   </span>
   <span class='ocr_line' id='line_1_2' title="bbox 300 360 2000 410; x_size 50">
    <span class='ocrx_word' id='word_1_4' title='bbox 300 360 500 410; x_wconf 95'>verträge</span>
    <span class='ocrx_word' id='word_1_5' title='bbox 520 360 700 410; x_wconf 95'>&amp;</span>
    <span class='ocrx_word' id='word_1_6' title='bbox 720 360 900 410; x_wconf 95'>A-</span>
   </span>
   <span class='ocr_line' id='line_1_3' title="bbox 300 420 2000 470; x_size 54">
    <span class='ocrx_word' id='word_1_7' title='bbox 300 420 500 470; x_wconf 95'>Klasse</span>
   </span>
  </p>
  <p class='ocr_par' id='par_1_2' title="bbox 300 500 2000 600">
   <span class='ocr_caption' id='line_1_4' title="bbox 300 500 2000 550; x_size 25">
    <span class='ocrx_word' id='word_1_8'><strong>Bild</strong></span>
    <span class='ocrx_word' id='word_1_9'> 1 </span>
   </span>
  </p>
  <p class='ocr_par' id='par_1_3'><span class='ocr_line' title="bbox 1 1 2 2"><span class='ocrx_word'> </span></span></p>
 </div>
</div>
</body></html>`
	got, err := paragraphs(hocr, 3, 300)
	if err != nil {
		t.Fatal(err)
	}
	want := []pdf.Paragraph{
		// A word is whole again, a hyphen before "und" and one before a
		// capital stay.
		{Text: "Miet- und Kaufverträge & A- Klasse", Size: 12, Page: 3},
		{Text: "Bild 1", Size: 6, Page: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if _, err := paragraphs("<html><body><p class='ocr_par'>", 1, 300); err == nil {
		t.Fatal("a cut-off hOCR is read")
	}
}

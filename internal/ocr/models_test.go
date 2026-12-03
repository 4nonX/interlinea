package ocr

import (
	"reflect"
	"strings"
	"testing"

	"github.com/4nonX/interlinea/langtag"
)

// fast are the models of tessdata_fast, at the commit `make tessdata`
// fetches.
const fast = `afr amh ara asm aze aze_cyrl bel ben bod bos bre bul cat ceb ces chi_sim chi_sim_vert chi_tra chi_tra_vert chr cos cym dan deu deu_latf div dzo ell eng enm epo equ est eus fao fas fil fin fra frk frm fry gla gle glg grc guj hat heb hin hrv hun hye iku ind isl ita ita_old jav jpn jpn_vert kan kat kat_old kaz khm kir kmr kor kor_vert lao lat lav lit ltz mal mar mkd mlt mon mri msa mya nep nld nor oci ori osd pan pol por pus que ron rus san sin slk slv snd spa spa_old sqi srp srp_latn sun swa swe syr tam tat tel tgk tha tir ton tur uig ukr urd uzb uzb_cyrl vie yid yor
script/Arabic script/Armenian script/Bengali script/Canadian_Aboriginal script/Cherokee script/Cyrillic script/Devanagari script/Ethiopic script/Fraktur script/Georgian script/Greek script/Gujarati script/Gurmukhi script/HanS script/HanS_vert script/HanT script/HanT_vert script/Hangul script/Hangul_vert script/Hebrew script/Japanese script/Japanese_vert script/Kannada script/Khmer script/Lao script/Latin script/Malayalam script/Myanmar script/Oriya script/Sinhala script/Syriac script/Tamil script/Telugu script/Thaana script/Thai script/Tibetan script/Vietnamese`

func TestModelFor(t *testing.T) {
	for tag, want := range map[string][]string{
		"de-DE":      {"deu"},
		"zh-TW":      {"chi_tra", "script/HanT"},
		"zh-CN":      {"chi_sim", "script/HanS"},
		"zh":         {"chi_sim"},
		"sr-Latn-RS": {"srp_latn", "script/Latin"},
		"sr-RS":      {"srp", "script/Cyrillic"},
		"nb-NO":      {"nor"},
		"fil-PH":     {"fil"},
		"zu-ZA":      {"script/Latin"},
		"hi-Deva":    {"hin", "script/Devanagari"},
		// A script without a model of its own, and a language without
		// one: Latin is tried.
		"ber-Tfng": {"script/Latin"},
	} {
		got := modelFor(tag)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", tag, got, want)
		}
	}
	// Every language the apps offer has a model of its own in the models
	// that come with Interlinea.
	have := map[string]bool{}
	for _, m := range strings.Fields(fast) {
		have[m] = true
	}
	for _, m := range models {
		if !have[m] {
			t.Errorf("%s is not a model", m)
		}
	}
	for _, m := range byScript {
		if !have[m] {
			t.Errorf("%s is not a model", m)
		}
	}
	for _, m := range scripts {
		if !have[m] {
			t.Errorf("%s is not a model", m)
		}
	}
	for _, l := range langtag.Languages() {
		if got := modelFor(l.Tag); got[0] == "script/Latin" || !have[got[0]] {
			t.Errorf("%s (%s) is read with %q", l.Tag, l.Name, got)
		}
	}
}

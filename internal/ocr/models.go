package ocr

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/4nonX/interlinea/langtag"
)

// models names Tesseract's model for each language, by the language's
// primary subtag (ISO 639-1 where there is one).
var models = map[string]string{
	"af": "afr", "am": "amh", "ar": "ara", "as": "asm", "az": "aze", "be": "bel", "bg": "bul", "bn": "ben",
	"bo": "bod", "br": "bre", "bs": "bos", "ca": "cat", "ceb": "ceb", "chr": "chr", "co": "cos", "cs": "ces",
	"cy": "cym", "da": "dan", "de": "deu", "dv": "div", "dz": "dzo", "el": "ell", "en": "eng", "eo": "epo",
	"es": "spa", "et": "est", "eu": "eus", "fa": "fas", "fi": "fin", "fil": "fil", "fo": "fao", "fr": "fra",
	"fy": "fry", "ga": "gle", "gd": "gla", "gl": "glg", "gu": "guj", "he": "heb", "hi": "hin", "hr": "hrv",
	"ht": "hat", "hu": "hun", "hy": "hye", "id": "ind", "is": "isl", "it": "ita", "iu": "iku", "iw": "heb",
	"ja": "jpn", "jv": "jav", "ka": "kat", "kk": "kaz", "km": "khm", "kmr": "kmr", "kn": "kan", "ko": "kor",
	"ku": "kmr", "ky": "kir", "la": "lat", "lb": "ltz", "lo": "lao", "lt": "lit", "lv": "lav", "mi": "mri",
	"mk": "mkd", "ml": "mal", "mn": "mon", "mo": "ron", "mr": "mar", "ms": "msa", "mt": "mlt", "my": "mya",
	"nb": "nor", "ne": "nep", "nl": "nld", "nn": "nor", "no": "nor", "oc": "oci", "or": "ori", "pa": "pan",
	"pl": "pol", "ps": "pus", "pt": "por", "qu": "que", "ro": "ron", "ru": "rus", "sa": "san", "sd": "snd",
	"si": "sin", "sk": "slk", "sl": "slv", "sq": "sqi", "sr": "srp", "su": "sun", "sv": "swe", "sw": "swa",
	"syr": "syr", "ta": "tam", "te": "tel", "tg": "tgk", "th": "tha", "ti": "tir", "tl": "fil", "to": "ton",
	"tr": "tur", "tt": "tat", "ug": "uig", "uk": "ukr", "ur": "urd", "uz": "uzb", "vi": "vie", "yi": "yid",
	"yo": "yor", "zh": "chi_sim",
}

// byScript is the model for a language written in another script than
// its usual one: Serbian, Azerbaijani and Uzbek in two, Chinese in its
// simplified and traditional characters.
var byScript = map[string]string{
	"sr-Latn": "srp_latn", "sr-Cyrl": "srp", "az-Cyrl": "aze_cyrl", "az-Latn": "aze",
	"uz-Cyrl": "uzb_cyrl", "uz-Latn": "uzb", "zh-Hant": "chi_tra", "zh-Hans": "chi_sim",
}

// scripts are the script models, for a language that has no model of its
// own: by the script its tag names.
var scripts = map[string]string{
	"Arab": "script/Arabic", "Armn": "script/Armenian", "Beng": "script/Bengali", "Cans": "script/Canadian_Aboriginal",
	"Cher": "script/Cherokee", "Cyrl": "script/Cyrillic", "Deva": "script/Devanagari", "Ethi": "script/Ethiopic",
	"Geor": "script/Georgian", "Grek": "script/Greek", "Gujr": "script/Gujarati", "Guru": "script/Gurmukhi",
	"Hans": "script/HanS", "Hant": "script/HanT", "Hang": "script/Hangul", "Kore": "script/Hangul", "Hebr": "script/Hebrew",
	"Jpan": "script/Japanese", "Knda": "script/Kannada", "Khmr": "script/Khmer", "Laoo": "script/Lao",
	"Latn": "script/Latin", "Mlym": "script/Malayalam", "Mymr": "script/Myanmar", "Orya": "script/Oriya",
	"Sinh": "script/Sinhala", "Syrc": "script/Syriac", "Taml": "script/Tamil", "Telu": "script/Telugu",
	"Thaa": "script/Thaana", "Thai": "script/Thai", "Tibt": "script/Tibetan",
}

// modelFor names the models that read a language, best first: the
// language's own, then the one of its script.
func modelFor(tag string) []string {
	norm, err := langtag.Normalize(tag)
	if err != nil {
		norm = tag
	}
	primary := strings.ToLower(langtag.Primary(norm))
	script := langtag.Script(norm)
	var out []string
	if m, ok := byScript[primary+"-"+script]; ok && script != "" {
		out = append(out, m)
	} else if m, ok := models[primary]; ok {
		out = append(out, m)
	}
	if m, ok := scripts[script]; ok {
		out = append(out, m)
	}
	// A language with no model and no script named is most likely
	// written in Latin letters, as most are that have none.
	if len(out) == 0 {
		out = append(out, "script/Latin")
	}
	return out
}

// ModelsIndex is the file every folder of models has: English's.
const ModelsIndex = "eng.traineddata"

// FindModels finds the folder of the text recognition models that come
// with Interlinea: next to the program, in ../share/interlinea or in
// ../Resources (a macOS app), then in the folders given. Empty if none
// is found.
func FindModels(more ...string) string {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		dir := filepath.Dir(exe)
		dirs = append(dirs,
			filepath.Join(dir, "tessdata"),
			filepath.Join(dir, "..", "share", "interlinea", "tessdata"),
			filepath.Join(dir, "..", "Resources", "tessdata"))
	}
	dirs = append(dirs, more...)
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if st, err := os.Stat(filepath.Join(d, ModelsIndex)); err == nil && st.Mode().IsRegular() {
			return filepath.Clean(d)
		}
	}
	return ""
}

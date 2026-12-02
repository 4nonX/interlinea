package tmx

import (
	"strings"
	"testing"
)

// Trados exports Word's non-breaking hyphen as &#x1E; and its optional
// hyphen as &#x1F;, references XML does not allow: the memory reads with
// the hyphens as Unicode has them.
func TestTradosHyphens(t *testing.T) {
	doc := `<?xml version="1.0" encoding="utf-8"?>
<tmx version="1.4"><header creationtool="SDL Language Platform" srclang="en-US" segtype="sentence" adminlang="en-US" datatype="xml" o-tmf="SDL TM8 Format"/><body>
<tu><tuv xml:lang="en-US"><seg>non&#x1E;breaking hy&#x1F;phen</seg></tuv><tuv xml:lang="fr-FR"><seg>trait d&#x1E;union</seg></tuv></tu>
</body></tmx>`
	r, err := NewReader(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	u, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Variants[0].Content.Plain(); got != "non‑breaking hy­phen" {
		t.Errorf("source %q", got)
	}
	if got := u.Variants[1].Content.Plain(); got != "trait d‑union" {
		t.Errorf("target %q", got)
	}
}

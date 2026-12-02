package xmlraw

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
)

func TestControlRefs(t *testing.T) {
	in := `<seg>non&#x1E;breaking, op&#x1f;tional, &#30;&#031;&#x0B;, &#9;&#xA;&#x2011; &amp;</seg>`
	want := `<seg>non&#x2011;breaking, op&#xAD;tional, &#x2011;&#xAD;, &#9;&#xA;&#x2011; &amp;</seg>`
	if got := string(ControlRefsToText([]byte(in))); got != want {
		t.Fatalf("bytes:\n%s\nwant\n%s", got, want)
	}
	// A reader that gives one byte at a time cuts every reference.
	got, err := io.ReadAll(ControlRefsReader(iotest.OneByteReader(bytes.NewReader([]byte(in)))))
	if err != nil || string(got) != want {
		t.Fatalf("reader: %q %v", got, err)
	}
}

func TestTokenizeKeepsControlRefs(t *testing.T) {
	data := []byte(`<a t="x&#x1E;y"><!-- &#x1E; --><b>non&#x1E;breaking</b><![CDATA[&#x1E;]]></a>`)
	root, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if root.Get("t") != "x\x1ey" || root.Child("b").InnerText() != "non\x1ebreaking" || string(root.Raw) != string(data) {
		t.Fatalf("read %q %q", root.Get("t"), root.Child("b").InnerText())
	}
	if got := EscapeTextRefs("non\x1ebreaking & <b>\x00"); got != "non&#x1E;breaking &amp; &lt;b&gt;" {
		t.Fatalf("written %q", got)
	}
}

package xmlraw

import (
	"bytes"
	"io"
	"regexp"
	"strconv"
)

// controlRef is a character reference to a control character XML 1.0
// does not allow (tab, line feed and carriage return are allowed).
var controlRef = regexp.MustCompile(`&#(?:[xX]0*([0-9a-fA-F]{1,2})|0*([0-9]{1,2}));`)

// ControlRefsToText replaces the character references to control
// characters that Trados and MultiTerm write into TMX and other XML (XML
// 1.0 allows none of them) with what they stand for in text that is read
// as text: Word's non-breaking hyphen (&#x1E;) with U+2011, its optional
// hyphen (&#x1F;) with a soft hyphen, and the rest with nothing. For
// bilingual files, which are written back, Tokenize keeps them as they
// are instead.
func ControlRefsToText(data []byte) []byte {
	if !bytes.Contains(data, []byte("&#")) {
		return data
	}
	return controlRef.ReplaceAllFunc(data, func(ref []byte) []byte {
		m := controlRef.FindSubmatch(ref)
		var code uint64
		if len(m[1]) > 0 {
			code, _ = strconv.ParseUint(string(m[1]), 16, 8)
		} else {
			code, _ = strconv.ParseUint(string(m[2]), 10, 8)
		}
		switch {
		case code == '\t' || code == '\n' || code == '\r' || code >= 0x20:
			return ref
		case code == 0x1E:
			return []byte("&#x2011;")
		case code == 0x1F:
			return []byte("&#xAD;")
		default:
			return nil
		}
	})
}

// ControlRefsReader is ControlRefsToText for a stream.
func ControlRefsReader(r io.Reader) io.Reader {
	return &controlRefReader{r: r, chunk: make([]byte, 32<<10)}
}

type controlRefReader struct {
	r          io.Reader
	chunk      []byte
	carry, out []byte
	err        error
}

func (c *controlRefReader) Read(p []byte) (int, error) {
	for len(c.out) == 0 {
		if c.err != nil {
			return 0, c.err
		}
		n, err := c.r.Read(c.chunk)
		data := append(c.carry, c.chunk[:n]...)
		c.carry = nil
		c.err = err
		if err == nil {
			// A reference cut by the end of the chunk waits for the rest.
			if i := bytes.LastIndexByte(data, '&'); i >= 0 && len(data)-i < 12 && bytes.IndexByte(data[i:], ';') < 0 {
				c.carry = append([]byte(nil), data[i:]...)
				data = data[:i]
			}
		}
		c.out = ControlRefsToText(data)
	}
	n := copy(p, c.out)
	c.out = c.out[n:]
	return n, nil
}

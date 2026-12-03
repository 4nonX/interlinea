package tesseract

import (
	"errors"
	"sort"
)

// aliasExports adds exports to a WebAssembly binary: each new name exports
// what the old name does, where the binary has the old name and not the
// new one. wazero's Emscripten imports call emscripten_stack_get_current
// and _emscripten_stack_restore, which the Emscripten that built
// tesseract-core.wasm exported as stackSave and stackRestore. The new
// exports go in name order, so the same binary always gives the same
// bytes (and the compilation cache finds it again).
func aliasExports(bin []byte, alias map[string]string) ([]byte, error) {
	if len(bin) < 8 || string(bin[:4]) != "\x00asm" {
		return nil, errors.New("not a WebAssembly binary")
	}
	bad := errors.New("the WebAssembly binary's export section can't be read")
	out := append([]byte(nil), bin[:8]...)
	for i := 8; i < len(bin); {
		id := bin[i]
		size, n := uleb(bin[i+1:])
		if n == 0 {
			return nil, errors.New("the WebAssembly binary has a section of no size")
		}
		start := i + 1 + n
		end := start + int(size)
		if size > uint64(len(bin)) || end > len(bin) {
			return nil, errors.New("a section runs out of the WebAssembly binary")
		}
		if id != 7 {
			out = append(out, bin[i:end]...)
			i = end
			continue
		}
		body := bin[start:end]
		count, cn := uleb(body)
		if cn == 0 {
			return nil, bad
		}
		entries := body[cn:]
		have := map[string][]byte{}
		j := 0
		for k := uint64(0); k < count; k++ {
			l, ln := uleb(entries[j:])
			p := j + ln + int(l)
			if ln == 0 || l > uint64(len(entries)) || p+1 > len(entries) {
				return nil, bad
			}
			name := string(entries[j+ln : p])
			_, in := uleb(entries[p+1:])
			if in == 0 {
				return nil, bad
			}
			have[name] = entries[p : p+1+in]
			j = p + 1 + in
		}
		names := make([]string, 0, len(alias))
		for newName := range alias {
			names = append(names, newName)
		}
		sort.Strings(names)
		var add []byte
		added := uint64(0)
		for _, newName := range names {
			if _, ok := have[newName]; ok {
				continue
			}
			desc, ok := have[alias[newName]]
			if !ok {
				continue
			}
			add = append(add, leb(uint64(len(newName)))...)
			add = append(add, newName...)
			add = append(add, desc...)
			added++
		}
		nb := append(leb(count+added), entries...)
		nb = append(nb, add...)
		out = append(out, id)
		out = append(out, leb(uint64(len(nb)))...)
		out = append(out, nb...)
		i = end
	}
	return out, nil
}

// uleb reads an unsigned LEB128 number: its value and how many bytes it
// took, 0 when it can't be read.
func uleb(b []byte) (uint64, int) {
	var r uint64
	var s uint
	for i, c := range b {
		r |= uint64(c&0x7f) << s
		if c < 0x80 {
			return r, i + 1
		}
		s += 7
		if s > 63 {
			return 0, 0
		}
	}
	return 0, 0
}

func leb(v uint64) []byte {
	var out []byte
	for {
		c := byte(v & 0x7f)
		v >>= 7
		if v != 0 {
			out = append(out, c|0x80)
			continue
		}
		return append(out, c)
	}
}

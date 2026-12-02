// Package sdlpackage reads Trados Studio project packages (.sdlppx) and
// writes return packages (.sdlrpx).
//
// Both are ZIP files with a project file (.sdlproj) at the root whose root
// element, PackageProject, says in its PackageType attribute which of the
// two it is, and a folder per language holding the bilingual SDLXLIFF
// files (the target-language folders are the ones to translate). A return
// package carries the same project file with PackageType="ReturnPackage"
// and the translated target files; translation memories and termbases are
// not sent back.
package sdlpackage

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/4nonX/interlinea/internal/unzip"
	"github.com/4nonX/interlinea/internal/xmlraw"
)

// Errors returned by this package.
var (
	ErrNotPackage = errors.New("sdlpackage: not a project package (no .sdlproj in the ZIP)")
	ErrNoFile     = errors.New("sdlpackage: the package has no such file")
)

// File is a bilingual file of the package.
type File struct {
	// Path inside the package, with forward slashes ("en-GB/Vertrag.docx.sdlxliff").
	Path string `json:"path"`
	// Lang is the language folder it sits in.
	Lang string `json:"lang"`
	// Target is true for files in a target-language folder.
	Target bool `json:"target"`
	Size   int  `json:"size"`
}

// Package describes a package's manifest and files.
type Package struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // ProjectPackage or ReturnPackage
	Guid        string   `json:"guid"`
	SourceLang  string   `json:"sourceLang"`
	TargetLangs []string `json:"targetLangs"`
	Project     string   `json:"project"` // path of the .sdlproj
	Files       []File   `json:"files"`
	// Other counts the remaining entries (translation memories,
	// termbases, file type settings), which stay in the package.
	Other int `json:"other"`
}

func readZip(data []byte) (*zip.Reader, error) {
	zr, err := unzip.Open(data)
	if err != nil {
		return nil, fmt.Errorf("sdlpackage: %w", err)
	}
	return zr, nil
}

func readEntry(f *zip.File) ([]byte, error) { return unzip.Read(f, 0) }

// entryPath is an entry's path with forward slashes and no leading one:
// Trados Studio 2015 and older write "de-DE\Vertrag.docx.sdlxliff". The
// entry keeps its own name when the package is written back.
func entryPath(f *zip.File) string {
	return strings.TrimPrefix(strings.ReplaceAll(f.Name, "\\", "/"), "/")
}

// projectFile finds the package's .sdlproj (at the root, else the first).
func projectFile(zr *zip.Reader) *zip.File {
	var found *zip.File
	for _, f := range zr.File {
		if strings.EqualFold(path.Ext(entryPath(f)), ".sdlproj") {
			if !strings.Contains(entryPath(f), "/") {
				return f
			}
			if found == nil {
				found = f
			}
		}
	}
	return found
}

// Open reads a package's manifest and lists its bilingual files.
func Open(data []byte) (*Package, error) {
	zr, err := readZip(data)
	if err != nil {
		return nil, err
	}
	pf := projectFile(zr)
	if pf == nil {
		return nil, ErrNotPackage
	}
	raw, err := readEntry(pf)
	if err != nil {
		return nil, fmt.Errorf("sdlpackage: %s: %w", pf.Name, err)
	}
	doc, err := xmlraw.Read(raw)
	if err != nil {
		return nil, fmt.Errorf("sdlpackage: %s: %w", pf.Name, err)
	}
	root := doc.Root
	p := &Package{Project: entryPath(pf), Name: root.Get("Name"), Type: root.Get("PackageType"), Guid: root.Get("PackageGuid")}
	if p.Name == "" {
		// Trados keeps the project's name in GeneralProjectInfo; the file
		// is named after it with the time the package was made.
		if gi := root.Child("GeneralProjectInfo"); gi != nil {
			p.Name = gi.Get("Name")
		}
	}
	if p.Name == "" {
		p.Name = strings.TrimSuffix(path.Base(p.Project), path.Ext(p.Project))
	}
	if ld := root.Child("LanguageDirections"); ld != nil {
		for _, d := range ld.Children("LanguageDirection") {
			if p.SourceLang == "" {
				p.SourceLang = d.Get("SourceLanguageCode")
			}
			if t := d.Get("TargetLanguageCode"); t != "" {
				p.TargetLangs = append(p.TargetLangs, t)
			}
		}
	}
	if p.SourceLang == "" {
		p.SourceLang = root.Get("SourceLanguageCode")
	}
	isTarget := map[string]bool{}
	for _, t := range p.TargetLangs {
		isTarget[strings.ToLower(t)] = true
	}
	if len(p.TargetLangs) == 0 {
		// A manifest without language directions: the file's own languages
		// tell which folders are targets.
		inferLanguages(zr, p, isTarget)
	}
	for _, f := range zr.File {
		name := entryPath(f)
		if f.FileInfo().IsDir() || strings.HasSuffix(name, "/") || f == pf {
			continue
		}
		if !strings.EqualFold(path.Ext(name), ".sdlxliff") {
			p.Other++
			continue
		}
		lang, _, _ := strings.Cut(name, "/")
		if !strings.Contains(name, "/") {
			lang = ""
		}
		p.Files = append(p.Files, File{Path: name, Lang: lang, Target: isTarget[strings.ToLower(lang)], Size: int(f.UncompressedSize64)})
	}
	sort.SliceStable(p.Files, func(i, j int) bool {
		if p.Files[i].Target != p.Files[j].Target {
			return p.Files[i].Target
		}
		return p.Files[i].Path < p.Files[j].Path
	})
	return p, nil
}

// inferLanguages reads the languages a package's SDLXLIFF files declare
// (from their first bytes) when the manifest names none.
func inferLanguages(zr *zip.Reader, p *Package, isTarget map[string]bool) {
	seen := map[string]bool{}
	for _, f := range zr.File {
		name := entryPath(f)
		if !strings.EqualFold(path.Ext(name), ".sdlxliff") || !strings.Contains(name, "/") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		head := make([]byte, 64<<10)
		n, _ := io.ReadFull(rc, head)
		rc.Close()
		src, tgt := attrValue(head[:n], "source-language"), attrValue(head[:n], "target-language")
		folder, _, _ := strings.Cut(name, "/")
		if p.SourceLang == "" && src != "" {
			p.SourceLang = src
		}
		if tgt != "" && strings.EqualFold(folder, tgt) && !seen[strings.ToLower(tgt)] {
			seen[strings.ToLower(tgt)] = true
			p.TargetLangs = append(p.TargetLangs, folder)
			isTarget[strings.ToLower(folder)] = true
		}
	}
}

func attrValue(b []byte, name string) string {
	i := bytes.Index(b, []byte(name+`="`))
	if i < 0 {
		return ""
	}
	rest := b[i+len(name)+2:]
	j := bytes.IndexByte(rest, '"')
	if j < 0 {
		return ""
	}
	return string(rest[:j])
}

// Read returns the bytes of a file of the package.
func Read(data []byte, name string) ([]byte, error) {
	zr, err := readZip(data)
	if err != nil {
		return nil, err
	}
	name = strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "/")
	for _, f := range zr.File {
		if entryPath(f) == name {
			return readEntry(f)
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNoFile, name)
}

// Return builds a return package from a project package, as Trados writes
// one (compared with a return package Trados made from its project
// package): the project file with PackageType="ReturnPackage", a new
// PackageGuid and the time it was made, and for each translated file the
// size and time stamp of its version, every other byte unchanged; and the
// SDLXLIFF files, the target files in translated replaced. Translation
// memories, termbases, reports and other entries are left out. Files
// translated by path must be target files of the package.
func Return(data []byte, translated map[string][]byte) ([]byte, error) {
	return returnAt(data, translated, time.Now().UTC(), newGuid())
}

func returnAt(data []byte, translated map[string][]byte, now time.Time, guid string) ([]byte, error) {
	zr, err := readZip(data)
	if err != nil {
		return nil, err
	}
	pkg, err := Open(data)
	if err != nil {
		return nil, err
	}
	targets := map[string]bool{}
	bilingual := map[string]bool{}
	for _, f := range pkg.Files {
		bilingual[f.Path] = true
		if f.Target {
			targets[f.Path] = true
		}
	}
	byPath := make(map[string][]byte, len(translated))
	for name, b := range translated {
		name = strings.TrimPrefix(strings.ReplaceAll(name, "\\", "/"), "/")
		if !targets[name] {
			return nil, fmt.Errorf("%w: %q is not a target file of the package", ErrNoFile, name)
		}
		byPath[name] = b
	}
	var out bytes.Buffer
	zw := zip.NewWriter(&out)
	for _, f := range zr.File {
		name := entryPath(f)
		switch {
		case name == pkg.Project:
			raw, err := readEntry(f)
			if err != nil {
				return nil, err
			}
			flipped, err := flip(raw, byPath, now, guid)
			if err != nil {
				return nil, err
			}
			if err := write(zw, f, flipped); err != nil {
				return nil, err
			}
		case bilingual[name]:
			if b, ok := byPath[name]; ok {
				if err := write(zw, f, b); err != nil {
					return nil, err
				}
			} else if err := zw.Copy(f); err != nil {
				return nil, err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func write(zw *zip.Writer, f *zip.File, b []byte) error {
	h := f.FileHeader
	h.CompressedSize64, h.UncompressedSize64, h.CRC32 = 0, 0, 0
	h.Method = zip.Deflate
	w, err := zw.CreateHeader(&h)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// flip makes a package's project file the return package's: the root's
// PackageType, PackageGuid and PackageCreatedAt, and the Size and
// FileTimeStamp of the file version of each translated file (found by its
// PhysicalPath), the rest as it was.
func flip(raw []byte, translated map[string][]byte, now time.Time, guid string) ([]byte, error) {
	doc, err := xmlraw.Read(raw)
	if err != nil {
		return nil, fmt.Errorf("sdlpackage: project file: %w", err)
	}
	root := doc.Root
	if root.Local != "PackageProject" {
		return nil, fmt.Errorf("sdlpackage: the project file's root is <%s>, not <PackageProject>", root.Name())
	}
	stamp := now.Format("2006-01-02T15:04:05.0000000Z")
	start := xmlraw.SetAttr(root.Start, "PackageType", "ReturnPackage")
	if root.Get("PackageGuid") != "" {
		start = xmlraw.SetAttr(start, "PackageGuid", guid)
	}
	if root.Get("PackageCreatedAt") != "" {
		start = xmlraw.SetAttr(start, "PackageCreatedAt", stamp)
	}
	edits := []xmlraw.Edit{{Span: root.StartTag(), With: start}}
	var visit func(n *xmlraw.Node)
	visit = func(n *xmlraw.Node) {
		for _, k := range n.Elements() {
			if k.Local == "FileVersion" {
				p := strings.TrimPrefix(strings.ReplaceAll(k.Get("PhysicalPath"), "\\", "/"), "/")
				if b, ok := translated[p]; ok {
					tag := k.Start
					if k.Get("Size") != "" {
						tag = xmlraw.SetAttr(tag, "Size", strconv.Itoa(len(b)))
					}
					if k.Get("FileTimeStamp") != "" {
						tag = xmlraw.SetAttr(tag, "FileTimeStamp", stamp)
					}
					edits = append(edits, xmlraw.Edit{Span: k.StartTag(), With: tag})
				}
				continue
			}
			visit(k)
		}
	}
	visit(root)
	out, err := xmlraw.Apply(doc.Data, edits)
	if err != nil {
		return nil, err
	}
	return doc.Encode(out), nil
}

// newGuid makes a random GUID (version 4) in the form Trados writes.
func newGuid() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

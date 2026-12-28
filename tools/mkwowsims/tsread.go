//go:build with_db

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// A reader for the constants of the WoWSims presets.ts and spec.ts files. It
// reads the project's own source each time the generator runs, so no value is
// copied by hand, and it stops at any syntax it does not know.
//
// Values: map[string]any, []any, string, float64, bool, enumValue (a proto
// enum value name), fileRef (an imported JSON or SIML file), tsCall.

type (
	enumValue string
	fileRef   string
	tsCall    struct {
		fn   string
		args []any // syntax nodes, evaluated on demand by arg
		file *tsFile
	}
)

// Syntax nodes.
type (
	nodeLit    struct{ v any }
	nodePath   struct{ parts []string } // a.b.c
	nodeObject struct{ entries []objEntry }
	nodeArray  struct{ items []any }
	nodeCall   struct {
		fn   []string
		args []any
	}
	objEntry struct {
		key    string
		spread bool
		value  any
	}
)

type tsFile struct {
	path    string
	src     string
	imports map[string]string // local name -> module path, for `* as X`, named and default imports
	reader  *tsReader
}

type tsReader struct {
	root  string // the ui folder
	files map[string]*tsFile
}

var (
	importRe  = regexp.MustCompile(`(?ms)^import (?:type )?(.+?) from '([^']+)';`)
	commentRe = regexp.MustCompile(`(?m)^\s*//.*$`)
	blockRe   = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

func (r *tsReader) file(path string) (*tsFile, error) {
	path = filepath.ToSlash(filepath.Clean(path))
	if f := r.files[path]; f != nil {
		return f, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	// Commented-out code goes first, so a hidden preset is never read.
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	src = commentRe.ReplaceAllString(blockRe.ReplaceAllString(src, ""), "")
	f := &tsFile{path: path, src: src, imports: map[string]string{}, reader: r}
	for _, m := range importRe.FindAllStringSubmatch(src, -1) {
		names, module := m[1], f.resolve(m[2])
		for _, n := range strings.Split(strings.Trim(names, "{} \n\t"), ",") {
			n = strings.TrimSpace(n)
			if i := strings.LastIndex(n, " as "); i >= 0 {
				n = n[i+4:]
			}
			if n != "" {
				f.imports[n] = module
			}
		}
	}
	r.files[path] = f
	return f, nil
}

// resolve turns an import path into a file path. Only relative paths and the
// @features alias are files the generator opens.
func (f *tsFile) resolve(module string) string {
	switch {
	case strings.HasPrefix(module, "."):
		return filepath.ToSlash(filepath.Join(filepath.Dir(f.path), module))
	case strings.HasPrefix(module, "@features/"):
		return f.reader.root + "/features/" + strings.TrimPrefix(module, "@features/")
	}
	return module
}

// constant evaluates `const name = ...` of the file.
func (f *tsFile) constant(name string) (any, error) {
	re := regexp.MustCompile(`(?m)^(?:export )?const ` + regexp.QuoteMeta(name) + `(?:: [^=\n]+)? = `)
	loc := re.FindAllStringIndex(f.src, -1)
	if len(loc) != 1 {
		return nil, fmt.Errorf("%s: %d declarations of %s, want 1", f.path, len(loc), name)
	}
	return f.evalAt(loc[0][1], name)
}

// specDefault evaluates one field of the `defaults` object of a spec.ts.
func (f *tsFile) specDefault(field string) (any, error) {
	start := strings.Index(f.src, "\n\tdefaults: {\n")
	if start < 0 {
		return nil, fmt.Errorf("%s: no defaults object", f.path)
	}
	end := strings.Index(f.src[start+1:], "\n\t},\n")
	if end < 0 {
		return nil, fmt.Errorf("%s: the defaults object does not end", f.path)
	}
	block := f.src[start : start+1+end]
	marker := "\n\t\t" + field + ": "
	i := strings.Index(block, marker)
	if i < 0 {
		return nil, fmt.Errorf("%s: defaults has no %s", f.path, field)
	}
	return f.evalAt(start+i+len(marker), "defaults."+field)
}

func (f *tsFile) evalAt(pos int, what string) (any, error) {
	p := &tsParser{src: f.src, pos: pos}
	n, err := p.expr()
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", f.path, what, err)
	}
	if end := p.peek(); end != ';' && end != ',' {
		return nil, fmt.Errorf("%s: %s: unread text after the value", f.path, what)
	}
	v, err := f.eval(n)
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", f.path, what, err)
	}
	return v, nil
}

func (f *tsFile) eval(n any) (any, error) {
	switch n := n.(type) {
	case nodeLit:
		return n.v, nil
	case nodeArray:
		out := []any{}
		for _, it := range n.items {
			v, err := f.eval(it)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case nodeObject:
		out := map[string]any{}
		for _, e := range n.entries {
			v, err := f.eval(e.value)
			if err != nil {
				return nil, err
			}
			if !e.spread {
				out[e.key] = v
				continue
			}
			m, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("a spread of something that is no object")
			}
			for k, x := range m {
				out[k] = x
			}
		}
		return out, nil
	case nodeCall:
		// Message.create(x) is x: the generated proto types only fill in zero values.
		if n.fn[len(n.fn)-1] == "create" {
			if len(n.args) != 1 {
				return nil, fmt.Errorf("%s with %d arguments", strings.Join(n.fn, "."), len(n.args))
			}
			return f.eval(n.args[0])
		}
		if n.fn[0] != "PresetUtils" {
			return nil, fmt.Errorf("call of %s, which this reader does not know", strings.Join(n.fn, "."))
		}
		return tsCall{fn: n.fn[1], args: n.args, file: f}, nil
	case nodePath:
		return f.evalPath(n.parts)
	}
	return nil, fmt.Errorf("unknown syntax %T", n)
}

func (f *tsFile) evalPath(parts []string) (any, error) {
	head := parts[0]
	module, imported := f.imports[head]
	switch {
	case !imported:
		v, err := f.constant(head)
		if err != nil {
			return nil, err
		}
		return member(v, parts[1:])
	case strings.HasPrefix(module, "@generated/proto/") && len(parts) == 2:
		return enumValue(parts[1]), nil
	case (strings.HasSuffix(module, ".json") || strings.HasSuffix(module, ".siml")) && len(parts) == 1:
		return fileRef(module), nil
	case strings.HasPrefix(module, f.reader.root):
		other, err := f.reader.file(module + ".ts")
		if err != nil {
			return nil, err
		}
		// `import * as Presets` puts the constant second, `import { X }` first.
		if !strings.Contains(f.src, "* as "+head+" from") {
			v, err := other.constant(head)
			if err != nil {
				return nil, err
			}
			return member(v, parts[1:])
		}
		if len(parts) < 2 {
			return nil, fmt.Errorf("%s names a module", head)
		}
		v, err := other.constant(parts[1])
		if err != nil {
			return nil, err
		}
		return member(v, parts[2:])
	}
	return nil, fmt.Errorf("%s comes from %s, which this reader does not know", strings.Join(parts, "."), module)
}

// member reads v.a.b. On a preset call, .gear, .data and .rotation are the
// value the preset was made from, as in app/preset_utils.ts.
func member(v any, parts []string) (any, error) {
	for _, p := range parts {
		switch x := v.(type) {
		case map[string]any:
			got, ok := x[p]
			if !ok {
				return nil, fmt.Errorf("no member %s", p)
			}
			v = got
		case tsCall:
			if !(x.fn == "makePresetGear" && p == "gear" || x.fn == "makePresetTalents" && p == "data") {
				return nil, fmt.Errorf("member %s of a %s", p, x.fn)
			}
			got, err := x.arg(1)
			if err != nil {
				return nil, err
			}
			v = got
		default:
			return nil, fmt.Errorf("member %s of a %T", p, v)
		}
	}
	return v, nil
}

func (c tsCall) arg(i int) (any, error) {
	if i >= len(c.args) {
		return nil, fmt.Errorf("%s has no argument %d", c.fn, i)
	}
	return c.file.eval(c.args[i])
}

// field evaluates one field of an object argument, leaving the others unread.
func (c tsCall) field(i int, key string) (any, bool, error) {
	if i >= len(c.args) {
		return nil, false, fmt.Errorf("%s has no argument %d", c.fn, i)
	}
	obj, ok := c.args[i].(nodeObject)
	if !ok {
		return nil, false, fmt.Errorf("argument %d of %s is no object", i, c.fn)
	}
	for _, e := range obj.entries {
		if e.spread {
			return nil, false, fmt.Errorf("argument %d of %s holds a spread", i, c.fn)
		}
		if e.key == key {
			v, err := c.file.eval(e.value)
			return v, true, err
		}
	}
	return nil, false, nil
}

type tsParser struct {
	src string
	pos int
}

func (p *tsParser) peek() byte {
	for p.pos < len(p.src) {
		switch {
		case strings.ContainsRune(" \t\n\r", rune(p.src[p.pos])):
			p.pos++
		case strings.HasPrefix(p.src[p.pos:], "//"):
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
		default:
			return p.src[p.pos]
		}
	}
	return 0
}

var (
	identRe  = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*`)
	numberRe = regexp.MustCompile(`^-?[0-9]+(?:\.[0-9]+)?`)
)

func (p *tsParser) match(re *regexp.Regexp) string {
	s := re.FindString(p.src[p.pos:])
	p.pos += len(s)
	return s
}

func (p *tsParser) fail(what string) error {
	return fmt.Errorf("line %d: %s", 1+strings.Count(p.src[:p.pos], "\n"), what)
}

func (p *tsParser) expr() (any, error) {
	c := p.peek()
	switch {
	case c == '{':
		return p.object()
	case c == '[':
		p.pos++
		items, err := p.list(']')
		return nodeArray{items}, err
	case c == '\'' || c == '"':
		end := strings.IndexByte(p.src[p.pos+1:], c)
		if end < 0 {
			return nil, p.fail("a string does not end")
		}
		s := p.src[p.pos+1 : p.pos+1+end]
		if strings.ContainsAny(s, "\\\n") {
			return nil, p.fail("a string with an escape")
		}
		p.pos += end + 2
		return nodeLit{s}, nil
	case c == '-' || c >= '0' && c <= '9':
		v, err := strconv.ParseFloat(p.match(numberRe), 64)
		if err != nil {
			return nil, p.fail("not a number")
		}
		return nodeLit{v}, nil
	}
	id := p.match(identRe)
	switch id {
	case "":
		return nil, p.fail("syntax this reader does not know")
	case "true", "false":
		return nodeLit{id == "true"}, nil
	}
	parts := []string{id}
	for p.peek() == '.' {
		p.pos++
		next := p.match(identRe)
		if next == "" {
			return nil, p.fail("no name after a dot")
		}
		parts = append(parts, next)
	}
	if p.peek() == '(' {
		p.pos++
		args, err := p.list(')')
		return nodeCall{parts, args}, err
	}
	return nodePath{parts}, nil
}

func (p *tsParser) list(end byte) ([]any, error) {
	var out []any
	for {
		if p.peek() == end {
			p.pos++
			return out, nil
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		if c := p.peek(); c == ',' {
			p.pos++
		} else if c != end {
			return nil, p.fail("a list this reader does not know")
		}
	}
}

func (p *tsParser) object() (any, error) {
	p.pos++
	var out nodeObject
	for {
		if p.peek() == '}' {
			p.pos++
			return out, nil
		}
		e := objEntry{spread: strings.HasPrefix(p.src[p.pos:], "...")}
		var err error
		if e.spread {
			p.pos += 3
			e.value, err = p.expr()
		} else if e.key = p.match(identRe); e.key == "" {
			return nil, p.fail("an object key this reader does not know")
		} else if p.peek() == ':' {
			p.pos++
			e.value, err = p.expr()
		} else {
			e.value = nodePath{[]string{e.key}} // { group } is { group: group }
		}
		if err != nil {
			return nil, err
		}
		out.entries = append(out.entries, e)
		if c := p.peek(); c == ',' {
			p.pos++
		} else if c != '}' {
			return nil, p.fail("an object this reader does not know")
		}
	}
}

// Package luasv reads the game's SavedVariables files and writes Lua data
// files, without ever executing Lua. The reader accepts only assignments of
// tables, strings, numbers, booleans and nil, with size and depth limits.
package luasv

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

const (
	MaxBytes = 64 << 20
	maxDepth = 40
)

// Table is a Lua table. Positional entries get the keys "1", "2", ...
type Table map[string]any

type parser struct {
	s   string
	pos int
}

// Parse returns the global assignments of a SavedVariables file.
func Parse(src []byte) (Table, error) {
	if len(src) > MaxBytes {
		return nil, errors.New("luasv: file too large")
	}
	p := &parser{s: strings.TrimPrefix(string(src), "\ufeff")}
	out := Table{}
	for {
		p.skip()
		if p.pos >= len(p.s) {
			return out, nil
		}
		name := p.ident()
		if name == "" {
			return nil, p.errf("expected a variable name")
		}
		p.skip()
		if !p.eat('=') {
			return nil, p.errf("expected '=' after %s", name)
		}
		v, err := p.value(0)
		if err != nil {
			return nil, err
		}
		out[name] = v
		p.skip()
		p.eat(';')
	}
}

func (p *parser) errf(f string, a ...any) error {
	line := 1 + strings.Count(p.s[:min(p.pos, len(p.s))], "\n")
	return fmt.Errorf("luasv: line %d: %s", line, fmt.Sprintf(f, a...))
}

func (p *parser) skip() {
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			p.pos++
		} else if strings.HasPrefix(p.s[p.pos:], "--") {
			if i := strings.IndexByte(p.s[p.pos:], '\n'); i >= 0 {
				p.pos += i
			} else {
				p.pos = len(p.s)
			}
		} else {
			return
		}
	}
}

func (p *parser) eat(c byte) bool {
	if p.pos < len(p.s) && p.s[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func isIdent(c byte, first bool) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (!first && c >= '0' && c <= '9')
}

func (p *parser) ident() string {
	start := p.pos
	for p.pos < len(p.s) && isIdent(p.s[p.pos], p.pos == start) {
		p.pos++
	}
	return p.s[start:p.pos]
}

func (p *parser) value(depth int) (any, error) {
	p.skip()
	if p.pos >= len(p.s) {
		return nil, p.errf("unexpected end of file")
	}
	c := p.s[p.pos]
	switch {
	case c == '{':
		return p.table(depth)
	case c == '"' || c == '\'':
		return p.str()
	case c == '-' || c == '.' || (c >= '0' && c <= '9'):
		return p.number()
	}
	switch id := p.ident(); id {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "nil":
		return nil, nil
	default:
		return nil, p.errf("unexpected %q (only data is accepted, not code)", id+p.s[p.pos:min(p.pos+1, len(p.s))])
	}
}

func (p *parser) number() (any, error) {
	start := p.pos
	for p.pos < len(p.s) && strings.IndexByte("+-.0123456789abcdefxABCDEFXinfINFnaNA", p.s[p.pos]) >= 0 {
		p.pos++
	}
	raw := p.s[start:p.pos]
	if strings.HasPrefix(raw, "0x") || strings.HasPrefix(raw, "-0x") {
		n, err := strconv.ParseInt(raw, 0, 64)
		if err != nil {
			return nil, p.errf("bad number %q", raw)
		}
		return float64(n), nil
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, p.errf("bad number %q", raw)
	}
	return f, nil
}

func (p *parser) str() (string, error) {
	quote := p.s[p.pos]
	p.pos++
	var b strings.Builder
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		p.pos++
		switch {
		case c == quote:
			return b.String(), nil
		case c == '\n':
			return "", p.errf("unfinished string")
		case c != '\\':
			b.WriteByte(c)
		default:
			if p.pos >= len(p.s) {
				return "", p.errf("unfinished string")
			}
			e := p.s[p.pos]
			p.pos++
			switch e {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'a':
				b.WriteByte(7)
			case 'b':
				b.WriteByte(8)
			case 'f':
				b.WriteByte(12)
			case 'v':
				b.WriteByte(11)
			case '\n':
				b.WriteByte('\n')
			case '\r':
				b.WriteByte('\n')
				p.eat('\n')
			default:
				if e >= '0' && e <= '9' {
					n := int(e - '0')
					for i := 0; i < 2 && p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9'; i++ {
						n = n*10 + int(p.s[p.pos]-'0')
						p.pos++
					}
					if n > 255 {
						return "", p.errf("bad escape")
					}
					b.WriteByte(byte(n))
				} else {
					b.WriteByte(e)
				}
			}
		}
	}
	return "", p.errf("unfinished string")
}

func (p *parser) table(depth int) (Table, error) {
	if depth >= maxDepth {
		return nil, p.errf("tables nested too deep")
	}
	p.pos++ // {
	t := Table{}
	next := 1
	for {
		p.skip()
		if p.eat('}') {
			return t, nil
		}
		if p.pos >= len(p.s) {
			return nil, p.errf("unfinished table")
		}
		var key string
		haveKey := false
		if p.s[p.pos] == '[' {
			p.pos++
			k, err := p.value(depth + 1)
			if err != nil {
				return nil, err
			}
			p.skip()
			if !p.eat(']') {
				return nil, p.errf("expected ']'")
			}
			switch kv := k.(type) {
			case string:
				key = kv
			case float64:
				key = formatNumber(kv)
			default:
				return nil, p.errf("unsupported table key")
			}
			haveKey = true
		} else if isIdent(p.s[p.pos], true) {
			save := p.pos
			id := p.ident()
			p.skip()
			if p.pos < len(p.s) && p.s[p.pos] == '=' && !strings.HasPrefix(p.s[p.pos:], "==") {
				key, haveKey = id, true
			} else {
				p.pos = save
			}
		}
		if haveKey {
			p.skip()
			if !p.eat('=') {
				return nil, p.errf("expected '=' after key")
			}
		} else {
			key = strconv.Itoa(next)
			next++
		}
		v, err := p.value(depth + 1)
		if err != nil {
			return nil, err
		}
		if v != nil {
			t[key] = v
		}
		p.skip()
		if !p.eat(',') && !p.eat(';') {
			p.skip()
			if !p.eat('}') {
				return nil, p.errf("expected ',' or '}'")
			}
			return t, nil
		}
	}
}

func formatNumber(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// Get walks nested tables by key.
func Get(v any, path ...string) any {
	for _, k := range path {
		t, ok := v.(Table)
		if !ok {
			return nil
		}
		v = t[k]
	}
	return v
}

// Str returns the string at path, or "".
func Str(v any, path ...string) string {
	s, _ := Get(v, path...).(string)
	return s
}

// Write renders "name = value" as Lua data. Supported values: nil, bool,
// string, ints, floats, []any / []string (as a list), map[string]any (keys
// sorted). Nil map values and empty optional fields are left out by callers.
func Write(name string, v any) ([]byte, error) {
	var b strings.Builder
	b.WriteString(name + " = ")
	if err := write(&b, v, 0); err != nil {
		return nil, err
	}
	b.WriteString("\n")
	return []byte(b.String()), nil
}

func write(b *strings.Builder, v any, depth int) error {
	ind := strings.Repeat("  ", depth+1)
	switch x := v.(type) {
	case nil:
		b.WriteString("nil")
	case bool:
		b.WriteString(strconv.FormatBool(x))
	case string:
		b.WriteString(Quote(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int32:
		b.WriteString(strconv.FormatInt(int64(x), 10))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return errors.New("luasv: cannot write NaN or infinity")
		}
		b.WriteString(strconv.FormatFloat(x, 'f', -1, 64))
	case []string:
		l := make([]any, len(x))
		for i, s := range x {
			l[i] = s
		}
		return write(b, l, depth)
	case []any:
		if len(x) == 0 {
			b.WriteString("{}")
			return nil
		}
		b.WriteString("{\n")
		for _, e := range x {
			b.WriteString(ind)
			if err := write(b, e, depth+1); err != nil {
				return err
			}
			b.WriteString(",\n")
		}
		b.WriteString(strings.Repeat("  ", depth) + "}")
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k, e := range x {
			if e != nil {
				keys = append(keys, k)
			}
		}
		if len(keys) == 0 {
			b.WriteString("{}")
			return nil
		}
		sort.Strings(keys)
		b.WriteString("{\n")
		for _, k := range keys {
			b.WriteString(ind + "[" + Quote(k) + "] = ")
			if err := write(b, x[k], depth+1); err != nil {
				return err
			}
			b.WriteString(",\n")
		}
		b.WriteString(strings.Repeat("  ", depth) + "}")
	default:
		return fmt.Errorf("luasv: cannot write %T", v)
	}
	return nil
}

// Quote returns s as a Lua string literal. Bytes above 127 pass through, so
// UTF-8 names stay readable.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 32 || c == 127:
			fmt.Fprintf(&b, `\%03d`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

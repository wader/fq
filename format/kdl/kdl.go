package kdl

// KDL 2.0, https://kdl.dev/spec/. Nodes map to objects the way XML elements do:
// arguments are "#arg", properties are their names, children are nested under
// the node name. Repeated children of the same name become an array.

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/bitio"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

//go:embed kdl.md
//go:embed kdl.jq
var kdlFS embed.FS

func init() {
	interp.RegisterFormat(
		format.KDL,
		&decode.Format{
			Description: "KDL document language",
			ProbeOrder:  format.ProbeOrderTextFuzzy,
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    decodeKDL,
			Functions:   []string{"_todisplay"},
		})
	interp.RegisterFS(kdlFS)
}

type parser struct {
	src []byte
	i   int
}

func (p *parser) peek() rune {
	if p.i >= len(p.src) {
		return 0
	}
	r, _ := utf8.DecodeRune(p.src[p.i:])
	if r == utf8.RuneError && p.i+1 <= len(p.src) && p.src[p.i] < utf8.RuneSelf {
		p.fail("invalid UTF-8")
	}
	return r
}

func (p *parser) bump() rune {
	r, n := utf8.DecodeRune(p.src[p.i:])
	p.i += n
	return r
}

func (p *parser) fail(msg string) {
	panic(fmt.Errorf("kdl: %s at byte %d", msg, p.i))
}

func (p *parser) skipSpace(newlines bool) {
	for {
		r := p.peek()
		switch {
		case r == 0:
			return
		case r == '/' && p.starts("//"):
			p.i += 2
			for p.peek() != 0 && !isNewline(p.peek()) {
				p.bump()
			}
		case r == '/' && p.starts("/*"):
			p.skipBlockComment()
		case r == '\\' && newlines:
			p.bump()
			for isSpace(p.peek()) {
				p.bump()
			}
			if p.starts("//") {
				p.i += 2
				for p.peek() != 0 && !isNewline(p.peek()) {
					p.bump()
				}
			}
			if !isNewline(p.peek()) && p.peek() != 0 {
				p.fail("line continuation needs a newline")
			}
			if p.peek() != 0 {
				p.bump()
			}
		case isNewline(r):
			if !newlines {
				return
			}
			p.bump()
		case isSpace(r):
			p.bump()
		default:
			return
		}
	}
}

func (p *parser) starts(s string) bool {
	return bytes.HasPrefix(p.src[p.i:], []byte(s))
}

func (p *parser) skipBlockComment() {
	p.i += 2
	depth := 1
	for depth > 0 {
		switch {
		case p.i >= len(p.src):
			p.fail("unclosed block comment")
		case p.starts("/*"):
			p.i += 2
			depth++
		case p.starts("*/"):
			p.i += 2
			depth--
		default:
			p.bump()
		}
	}
}

func isNewline(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u000b' || r == '\u000c' || r == '\u0085' || r == '\u2028' || r == '\u2029'
}

func isSpace(r rune) bool {
	return unicode.IsSpace(r) && !isNewline(r)
}

func (p *parser) slashdash() bool {
	p.skipSpace(false)
	if !p.starts("/-") {
		return false
	}
	p.i += 2
	p.skipSpace(true)
	return true
}

func (p *parser) nodes() []any {
	var out []any
	for {
		p.skipSpace(true)
		if p.peek() == 0 || p.peek() == '}' {
			return out
		}
		skip := p.slashdash()
		node := p.node()
		if !skip {
			out = append(out, node)
		}
		p.skipSpace(false)
		if isNewline(p.peek()) || p.peek() == ';' {
			p.bump()
		}
	}
}

func (p *parser) node() map[string]any {
	typeName := p.typeAnnotation()
	name := p.string()
	var args []any
	props := map[string]any{}
	var children []any
	for {
		p.skipSpace(false)
		if p.peek() == 0 || isNewline(p.peek()) || p.peek() == ';' || p.peek() == '}' {
			break
		}
		if p.starts("/-") {
			p.i += 2
			p.skipSpace(true)
			if p.peek() == '{' {
				p.children()
			} else {
				p.entry(true)
			}
			continue
		}
		if p.peek() == '{' {
			children = p.children()
			continue
		}
		key, value := p.entry(false)
		if key == "" {
			args = append(args, value)
		} else {
			props[key] = value
		}
	}
	body := map[string]any{}
	if typeName != "" {
		body["#type"] = typeName
	}
	if len(args) > 0 {
		body["#arg"] = args
	}
	for k, v := range props {
		body[k] = v
	}
	if len(children) > 0 {
		body["#child"] = groupChildren(children)
	}
	return map[string]any{name: body}
}

func (p *parser) entry(discard bool) (string, any) {
	start := p.i
	typeName := p.typeAnnotation()
	p.skipSpace(false)
	if p.peek() == 0 {
		p.fail("missing value")
	}
	// a property key is a string immediately followed by '='
	if p.looksLikeString() {
		mark := p.i
		s := p.string()
		if p.peek() == '=' {
			p.bump()
			p.skipSpace(false)
			if discard {
				p.value()
				return "", nil
			}
			return s, annotate(typeName, p.value())
		}
		p.i = mark
	}
	p.i = start
	typeName = p.typeAnnotation()
	if discard {
		p.value()
		return "", nil
	}
	return "", annotate(typeName, p.value())
}

func annotate(typeName string, value any) any {
	if typeName == "" {
		return value
	}
	return map[string]any{"#type": typeName, "#value": value}
}

func (p *parser) looksLikeString() bool {
	r := p.peek()
	return r == '"' || r == '#' || (r != 0 && isIdentChar(r))
}

func (p *parser) children() []any {
	if p.peek() != '{' {
		p.fail("expected '{'")
	}
	p.bump()
	nodes := p.nodes()
	if p.peek() != '}' {
		p.fail("unclosed children block")
	}
	p.bump()
	return nodes
}

func groupChildren(nodes []any) any {
	grouped := map[string]any{}
	var order []string
	for _, node := range nodes {
		one, ok := node.(map[string]any)
		if !ok || len(one) != 1 {
			continue
		}
		var name string
		var body any
		for name, body = range one {
		}
		cur, seen := grouped[name]
		if !seen {
			grouped[name] = body
			order = append(order, name)
			continue
		}
		list, isList := cur.([]any)
		if !isList {
			list = []any{cur}
		}
		grouped[name] = append(list, body)
	}
	if len(order) == 1 {
		return map[string]any{order[0]: grouped[order[0]]}
	}
	out := map[string]any{}
	for _, name := range order {
		out[name] = grouped[name]
	}
	return out
}

func (p *parser) typeAnnotation() string {
	p.skipSpace(false)
	if p.peek() != '(' {
		return ""
	}
	p.bump()
	p.skipSpace(true)
	name := p.string()
	p.skipSpace(true)
	if p.peek() != ')' {
		p.fail("unclosed type annotation")
	}
	p.bump()
	return name
}

func (p *parser) value() any {
	p.skipSpace(false)
	r := p.peek()
	switch {
	case r == '"':
		return p.string()
	case r == '#':
		return p.hashValue()
	case r == '+' || r == '-' || unicode.IsDigit(r):
		return p.numberOrIdent()
	case isIdentChar(r):
		return p.string()
	default:
		p.fail("expected a value")
		return nil
	}
}

func (p *parser) hashValue() any {
	if p.starts("#true") && !isIdentChar(p.after("#true")) {
		p.i += 5
		return true
	}
	if p.starts("#false") && !isIdentChar(p.after("#false")) {
		p.i += 6
		return false
	}
	if p.starts("#null") && !isIdentChar(p.after("#null")) {
		p.i += 5
		return nil
	}
	if p.starts("#inf") && !isIdentChar(p.after("#inf")) {
		p.i += 4
		return "inf"
	}
	if p.starts("#-inf") && !isIdentChar(p.after("#-inf")) {
		p.i += 5
		return "-inf"
	}
	if p.starts("#nan") && !isIdentChar(p.after("#nan")) {
		p.i += 4
		return "nan"
	}
	if p.peek() == '#' {
		return p.rawString()
	}
	p.fail("unknown keyword")
	return nil
}

func (p *parser) after(s string) rune {
	r, _ := utf8.DecodeRune(p.src[p.i+len(s):])
	return r
}

func (p *parser) numberOrIdent() any {
	start := p.i
	if p.peek() == '+' || p.peek() == '-' {
		p.bump()
	}
	if isIdentChar(p.peek()) && !unicode.IsDigit(p.peek()) && p.peek() != '.' {
		p.i = start
		return p.string()
	}
	p.i = start
	return p.number()
}

func (p *parser) number() any {
	start := p.i
	sign := 1
	if p.peek() == '+' || p.peek() == '-' {
		if p.peek() == '-' {
			sign = -1
		}
		p.bump()
	}
	base := 10
	switch {
	case p.starts("0x") || p.starts("0X"):
		p.i += 2
		base = 16
	case p.starts("0o") || p.starts("0O"):
		p.i += 2
		base = 8
	case p.starts("0b") || p.starts("0B"):
		p.i += 2
		base = 2
	}
	digits := p.digits(base)
	frac := ""
	if base == 10 && p.peek() == '.' {
		p.bump()
		frac = p.digits(10)
	}
	exp := ""
	if base == 10 && (p.peek() == 'e' || p.peek() == 'E') {
		p.bump()
		if p.peek() == '+' || p.peek() == '-' {
			exp += string(p.bump())
		}
		exp += p.digits(10)
	}
	if digits == "" || (frac == "" && p.peek() == '.') {
		p.fail("bad number")
	}
	raw := digits
	if frac != "" {
		raw += "." + frac
	}
	if exp != "" {
		raw += "e" + exp
	}
	if sign < 0 {
		raw = "-" + raw
	}
	if base != 10 {
		n, err := strconv.ParseInt(strings.ReplaceAll(digits, "_", ""), base, 64)
		if err != nil {
			p.fail("bad integer")
		}
		if sign < 0 {
			n = -n
		}
		return n
	}
	if frac == "" && exp == "" {
		n, err := strconv.ParseInt(strings.ReplaceAll(digits, "_", ""), 10, 64)
		if err == nil {
			if sign < 0 {
				n = -n
			}
			return n
		}
	}
	f, err := strconv.ParseFloat(strings.ReplaceAll(raw, "_", ""), 64)
	if err != nil {
		p.fail("bad number")
	}
	_ = start
	return f
}

func (p *parser) digits(base int) string {
	var b strings.Builder
	for {
		r := p.peek()
		if r == '_' {
			p.bump()
			continue
		}
		if digitValue(r) < 0 || digitValue(r) >= base {
			break
		}
		b.WriteRune(p.bump())
	}
	if b.Len() == 0 {
		p.fail("expected digits")
	}
	return b.String()
}

func digitValue(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	default:
		return -1
	}
}

func (p *parser) string() string {
	switch p.peek() {
	case '"':
		return p.quoted()
	case '#':
		return p.rawString()
	default:
		return p.identifier()
	}
}

func (p *parser) identifier() string {
	start := p.i
	if !isIdentChar(p.peek()) {
		p.fail("expected an identifier")
	}
	for isIdentChar(p.peek()) {
		p.bump()
	}
	s := string(p.src[start:p.i])
	switch s {
	case "true", "false", "null", "inf", "-inf", "nan":
		p.fail("keyword is not an identifier")
	}
	return s
}

func isIdentChar(r rune) bool {
	if r == 0 || unicode.IsSpace(r) || isNewline(r) {
		return false
	}
	switch r {
	case '\\', '/', '(', ')', '{', '}', ';', '[', ']', '"', '#', '=':
		return false
	}
	return r >= 0x20 && r != 0x7f
}

func (p *parser) quoted() string {
	if !p.starts(`"`) {
		p.fail("expected a quoted string")
	}
	p.i++
	var b strings.Builder
	for {
		if p.i >= len(p.src) {
			p.fail("unclosed string")
		}
		r := p.bump()
		switch r {
		case '"':
			return b.String()
		case '\\':
			if r := p.escape(); r != utf8.RuneError {
				b.WriteRune(r)
			}
		case '\n', '\r':
			p.fail("newline in quoted string")
		default:
			b.WriteRune(r)
		}
	}
}

func (p *parser) escape() rune {
	if p.i >= len(p.src) {
		p.fail("bad escape")
	}
	r := p.bump()
	switch r {
	case '"', '\\':
		return r
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	case 'b':
		return '\b'
	case 'f':
		return '\f'
	case 's':
		return ' '
	case 'u':
		if p.peek() != '{' {
			p.fail("bad unicode escape")
		}
		p.bump()
		hex := p.digits(16)
		if p.peek() != '}' {
			p.fail("bad unicode escape")
		}
		p.bump()
		n, err := strconv.ParseInt(hex, 16, 32)
		if err != nil || !utf8.ValidRune(rune(n)) {
			p.fail("bad unicode escape")
		}
		return rune(n)
	default:
		if isSpace(r) || isNewline(r) {
			for isSpace(p.peek()) || isNewline(p.peek()) {
				p.bump()
			}
			return utf8.RuneError // caller drops this
		}
		p.fail("bad escape")
		return 0
	}
}

func (p *parser) rawString() string {
	hashes := 0
	for p.peek() == '#' {
		hashes++
		p.bump()
	}
	if p.peek() != '"' {
		p.fail("expected a raw string")
	}
	p.bump()
	start := p.i
	end := bytes.Index(p.src[p.i:], append([]byte{'"'}, bytes.Repeat([]byte("#"), hashes)...))
	if end < 0 {
		p.fail("unclosed raw string")
	}
	s := string(p.src[start : p.i+end])
	p.i += end + 1 + hashes
	return s
}

func decodeKDL(d *decode.D) any {
	br := bitio.NewIOReadSeeker(d.RawLen(d.Len()))
	src, err := io.ReadAll(br)
	if err != nil {
		d.Fatalf("%s", err)
	}
	if len(src) == 0 || !utf8.Valid(src) {
		d.Fatalf("invalid UTF-8")
	}
	p := &parser{src: src}
	var nodes []any
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(decode.DecoderError); ok {
					panic(r)
				}
				if err, ok := r.(error); ok {
					d.Fatalf("%s", err)
				}
				panic(r)
			}
		}()
		nodes = p.nodes()
		p.skipSpace(true)
		if p.i < len(p.src) {
			p.fail("trailing data")
		}
	}()
	d.Value.V = &scalar.Any{Actual: groupChildren(nodes)}
	d.Value.Range.Len = d.Len()
	return nil
}

package protocol

import (
	"errors"
	"strconv"
	"unicode/utf8"
)

var (
	ErrSyntax   = errors.New("bad json")
	ErrNoCmd    = errors.New("missing cmd")
	ErrType     = errors.New("wrong type")
	ErrTooDeep  = errors.New("too deeply nested")
	ErrBadColor = errors.New("bad color")
)

const maxDepth = 8

type parser struct {
	b   []byte
	pos int
}

// Parse decodes one JSON object into a Command. Unknown keys are skipped.
func Parse(line []byte) (Command, error) {
	p := parser{b: line}
	var c Command
	if err := p.object(&c); err != nil {
		return c, err
	}
	p.ws()
	if p.pos != len(p.b) {
		return c, ErrSyntax
	}
	if c.Cmd == "" {
		return c, ErrNoCmd
	}
	return c, nil
}

func (p *parser) ws() {
	for p.pos < len(p.b) {
		switch p.b[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
		default:
			return
		}
	}
}

func (p *parser) peek() byte {
	if p.pos < len(p.b) {
		return p.b[p.pos]
	}
	return 0
}

func (p *parser) expect(ch byte) error {
	p.ws()
	if p.peek() != ch {
		return ErrSyntax
	}
	p.pos++
	return nil
}

func (p *parser) object(c *Command) error {
	if err := p.expect('{'); err != nil {
		return err
	}
	p.ws()
	if p.peek() == '}' {
		p.pos++
		return nil
	}
	for {
		p.ws()
		key, err := p.str()
		if err != nil {
			return err
		}
		if err := p.expect(':'); err != nil {
			return err
		}
		p.ws()
		if err := p.field(c, key); err != nil {
			return err
		}
		p.ws()
		switch p.peek() {
		case ',':
			p.pos++
		case '}':
			p.pos++
			return nil
		default:
			return ErrSyntax
		}
	}
}

func (p *parser) field(c *Command, key string) error {
	var err error
	switch key {
	case "cmd":
		c.Cmd, err = p.str()
	case "id":
		start := p.pos
		if err = p.skip(0); err != nil {
			return err
		}
		c.ID = string(p.b[start:p.pos])
		c.Set |= FID
	case "name":
		c.Name, err = p.str()
		c.Set |= FName
	case "fallback":
		c.Fallback, err = p.str()
		c.Set |= FFallback
	case "speed":
		c.Speed, err = p.num()
		c.Set |= FSpeed
	case "period":
		c.Period, err = p.num()
		c.Set |= FPeriod
	case "density":
		c.Density, err = p.num()
		c.Set |= FDensity
	case "level":
		c.Level, err = p.num()
		c.Set |= FLevel
	case "seconds":
		c.Seconds, err = p.num()
		c.Set |= FSeconds
	case "value":
		c.Value, err = p.num()
		c.Set |= FValue
	case "loops":
		c.Loops, err = p.integer()
		c.Set |= FLoops
	case "ms":
		c.Ms, err = p.integer()
		c.Set |= FMs
	case "timeout":
		c.Timeout, err = p.integer()
		c.Set |= FTimeout
	case "enabled":
		c.Enabled, err = p.boolean()
		c.Set |= FEnabled
	case "reverse":
		c.Reverse, err = p.boolean()
		c.Set |= FReverse
	case "interpolate":
		c.Interpolate, err = p.boolean()
		c.Set |= FInterpolate
	case "color":
		c.Color, err = p.color()
		c.Set |= FColor
	case "color2":
		c.Color2, err = p.color()
		c.Set |= FColor2
	default:
		err = p.skip(0)
	}
	return err
}

// skip consumes any JSON value without interpreting it.
func (p *parser) skip(depth int) error {
	if depth > maxDepth {
		return ErrTooDeep
	}
	p.ws()
	switch ch := p.peek(); {
	case ch == '"':
		_, err := p.str()
		return err
	case ch == '{':
		p.pos++
		p.ws()
		if p.peek() == '}' {
			p.pos++
			return nil
		}
		for {
			p.ws()
			if _, err := p.str(); err != nil {
				return err
			}
			if err := p.expect(':'); err != nil {
				return err
			}
			if err := p.skip(depth + 1); err != nil {
				return err
			}
			p.ws()
			if p.peek() == ',' {
				p.pos++
				continue
			}
			return p.expect('}')
		}
	case ch == '[':
		p.pos++
		p.ws()
		if p.peek() == ']' {
			p.pos++
			return nil
		}
		for {
			if err := p.skip(depth + 1); err != nil {
				return err
			}
			p.ws()
			if p.peek() == ',' {
				p.pos++
				continue
			}
			return p.expect(']')
		}
	case ch == 't' || ch == 'f':
		_, err := p.boolean()
		return err
	case ch == 'n':
		return p.literal("null")
	case ch == '-' || (ch >= '0' && ch <= '9'):
		_, err := p.num()
		return err
	}
	return ErrSyntax
}

func (p *parser) literal(s string) error {
	if p.pos+len(s) > len(p.b) || string(p.b[p.pos:p.pos+len(s)]) != s {
		return ErrSyntax
	}
	p.pos += len(s)
	return nil
}

func (p *parser) boolean() (bool, error) {
	p.ws()
	if p.pos >= len(p.b) {
		return false, ErrSyntax
	}
	switch p.peek() {
	case 't':
		return true, p.literal("true")
	case 'f':
		return false, p.literal("false")
	}
	return false, ErrType
}

func (p *parser) num() (float64, error) {
	p.ws()
	start := p.pos
	for p.pos < len(p.b) {
		ch := p.b[p.pos]
		if (ch >= '0' && ch <= '9') || ch == '-' || ch == '+' || ch == '.' || ch == 'e' || ch == 'E' {
			p.pos++
			continue
		}
		break
	}
	if start == p.pos {
		if p.pos >= len(p.b) {
			return 0, ErrSyntax
		}
		return 0, ErrType
	}
	f, err := strconv.ParseFloat(string(p.b[start:p.pos]), 64)
	if err != nil {
		return 0, ErrSyntax
	}
	return f, nil
}

func (p *parser) integer() (int, error) {
	f, err := p.num()
	if err != nil {
		return 0, err
	}
	return int(f), nil
}

// color accepts [r,g,b] or a "#rrggbb" / "rrggbb" string.
func (p *parser) color() ([3]uint8, error) {
	var c [3]uint8
	p.ws()
	if p.peek() == '"' {
		s, err := p.str()
		if err != nil {
			return c, err
		}
		if len(s) > 0 && s[0] == '#' {
			s = s[1:]
		}
		if len(s) != 6 {
			return c, ErrBadColor
		}
		for i := 0; i < 3; i++ {
			v, err := strconv.ParseUint(s[i*2:i*2+2], 16, 8)
			if err != nil {
				return c, ErrBadColor
			}
			c[i] = uint8(v)
		}
		return c, nil
	}
	if err := p.expect('['); err != nil {
		return c, ErrBadColor
	}
	for i := 0; i < 3; i++ {
		f, err := p.num()
		if err != nil {
			return c, ErrBadColor
		}
		if f < 0 || f > 255 {
			return c, ErrBadColor
		}
		c[i] = uint8(f)
		if i < 2 {
			if err := p.expect(','); err != nil {
				return c, ErrBadColor
			}
		}
	}
	if err := p.expect(']'); err != nil {
		return c, ErrBadColor
	}
	return c, nil
}

func (p *parser) str() (string, error) {
	p.ws()
	if p.pos >= len(p.b) {
		return "", ErrSyntax
	}
	if p.peek() != '"' {
		return "", ErrType
	}
	p.pos++
	// Fast path: no escapes.
	start := p.pos
	for p.pos < len(p.b) {
		ch := p.b[p.pos]
		if ch == '"' {
			s := string(p.b[start:p.pos])
			p.pos++
			return s, nil
		}
		if ch == '\\' {
			break
		}
		p.pos++
	}
	// Slow path with escapes.
	out := append([]byte(nil), p.b[start:p.pos]...)
	for p.pos < len(p.b) {
		ch := p.b[p.pos]
		p.pos++
		switch ch {
		case '"':
			return string(out), nil
		case '\\':
			if p.pos >= len(p.b) {
				return "", ErrSyntax
			}
			esc := p.b[p.pos]
			p.pos++
			switch esc {
			case '"', '\\', '/':
				out = append(out, esc)
			case 'n':
				out = append(out, '\n')
			case 't':
				out = append(out, '\t')
			case 'r':
				out = append(out, '\r')
			case 'b':
				out = append(out, '\b')
			case 'f':
				out = append(out, '\f')
			case 'u':
				if p.pos+4 > len(p.b) {
					return "", ErrSyntax
				}
				v, err := strconv.ParseUint(string(p.b[p.pos:p.pos+4]), 16, 32)
				if err != nil {
					return "", ErrSyntax
				}
				p.pos += 4
				out = utf8.AppendRune(out, rune(v))
			default:
				return "", ErrSyntax
			}
		default:
			out = append(out, ch)
		}
	}
	return "", ErrSyntax
}

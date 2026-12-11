package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// This parser retains number lexemes and rejects duplicate decoded names.
// encoding/json alone replaces invalid Unicode and discards duplicate names.
type profileError string

func (e profileError) Error() string { return string(e) }

const (
	schemaError    profileError = "SchemaError"
	numericError   profileError = "NumericError"
	unicodeError   profileError = "UnicodeError_"
	duplicateError profileError = "DuplicateKeyError"
	limitError     profileError = "LimitError"
	safeInteger                 = int64(9007199254740991)
)

var numberPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
var timestampPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{6}Z$`)

type parser struct {
	data []byte
	pos  int
}

func parseWire(data []byte) (any, error) {
	if !utf8.Valid(data) || bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) {
		return nil, schemaError
	}
	p := parser{data: data}
	value, err := p.value(0)
	p.space()
	if err != nil {
		return nil, err
	}
	if p.pos != len(data) {
		return nil, schemaError
	}
	return value, nil
}

func (p *parser) space() {
	for p.pos < len(p.data) && strings.ContainsRune(" \t\r\n", rune(p.data[p.pos])) {
		p.pos++
	}
}

func (p *parser) take(ch byte) bool {
	p.space()
	if p.pos < len(p.data) && p.data[p.pos] == ch {
		p.pos++
		return true
	}
	return false
}

func (p *parser) stringValue() (string, error) {
	p.space()
	start := p.pos
	if !p.take('"') {
		return "", schemaError
	}
	for p.pos < len(p.data) {
		ch := p.data[p.pos]
		p.pos++
		switch {
		case ch == '"':
			var value string
			if json.Unmarshal(p.data[start:p.pos], &value) != nil {
				return "", schemaError
			}
			return value, nil
		case ch < 0x20:
			return "", schemaError
		case ch == '\\':
			if p.pos >= len(p.data) {
				return "", schemaError
			}
			escape := p.data[p.pos]
			p.pos++
			if escape != 'u' {
				if !strings.ContainsRune(`"\/bfnrt`, rune(escape)) {
					return "", schemaError
				}
				continue
			}
			code, err := p.hexUnit()
			if err != nil {
				return "", err
			}
			if code >= 0xdc00 && code <= 0xdfff {
				return "", unicodeError
			}
			if code >= 0xd800 && code <= 0xdbff {
				if p.pos+2 > len(p.data) || string(p.data[p.pos:p.pos+2]) != `\u` {
					return "", unicodeError
				}
				p.pos += 2
				low, err := p.hexUnit()
				if err != nil || low < 0xdc00 || low > 0xdfff {
					return "", unicodeError
				}
			}
		}
	}
	return "", schemaError
}

func (p *parser) hexUnit() (uint64, error) {
	if p.pos+4 > len(p.data) {
		return 0, schemaError
	}
	value, err := strconv.ParseUint(string(p.data[p.pos:p.pos+4]), 16, 16)
	if err != nil {
		return 0, schemaError
	}
	p.pos += 4
	return value, nil
}

func (p *parser) value(depth int) (any, error) {
	// Bound this test utility's parser stack independently of the profile limit.
	if depth > 256 {
		return nil, limitError
	}
	p.space()
	if p.pos == len(p.data) {
		return nil, schemaError
	}
	switch p.data[p.pos] {
	case '"':
		return p.stringValue()
	case '{':
		p.pos++
		object := map[string]any{}
		if p.take('}') {
			return object, nil
		}
		for {
			key, err := p.stringValue()
			if err != nil {
				return nil, err
			}
			if _, exists := object[key]; exists {
				return nil, duplicateError
			}
			if !p.take(':') {
				return nil, schemaError
			}
			object[key], err = p.value(depth + 1)
			if err != nil {
				return nil, err
			}
			if p.take('}') {
				return object, nil
			}
			if !p.take(',') {
				return nil, schemaError
			}
		}
	case '[':
		p.pos++
		array := []any{}
		if p.take(']') {
			return array, nil
		}
		for {
			item, err := p.value(depth + 1)
			if err != nil {
				return nil, err
			}
			array = append(array, item)
			if p.take(']') {
				return array, nil
			}
			if !p.take(',') {
				return nil, schemaError
			}
		}
	}
	start := p.pos
	for p.pos < len(p.data) && !strings.ContainsRune(" \t\r\n,]}:", rune(p.data[p.pos])) {
		p.pos++
	}
	token := string(p.data[start:p.pos])
	switch token {
	case "true":
		return true, nil
	case "false":
		return false, nil
	case "null":
		return nil, nil
	case "NaN", "Infinity", "-Infinity":
		return nil, numericError
	}
	if !numberPattern.MatchString(token) {
		return nil, schemaError
	}
	if strings.ContainsAny(token, ".eE") || token == "-0" {
		return nil, numericError
	}
	value, err := strconv.ParseInt(token, 10, 64)
	if err != nil || value < -safeInteger || value > safeInteger {
		return nil, numericError
	}
	return value, nil
}

func utf16Less(a, b string) bool {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

func quote(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", unicodeError
	}
	if len(value) > 32768 {
		return "", limitError
	}
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range value {
		switch r {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case '\b':
			out.WriteString(`\b`)
		case '\t':
			out.WriteString(`\t`)
		case '\n':
			out.WriteString(`\n`)
		case '\f':
			out.WriteString(`\f`)
		case '\r':
			out.WriteString(`\r`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&out, `\u%04x`, r)
			} else {
				out.WriteRune(r)
			}
		}
	}
	out.WriteByte('"')
	return out.String(), nil
}

func canonical(value any, depth int) (string, error) {
	switch v := value.(type) {
	case nil:
		return "null", nil
	case bool:
		return strconv.FormatBool(v), nil
	case int64:
		if v < -safeInteger || v > safeInteger {
			return "", numericError
		}
		return strconv.FormatInt(v, 10), nil
	case string:
		return quote(v)
	case []any:
		if depth > 16 {
			return "", limitError
		}
		parts := make([]string, len(v))
		for i, item := range v {
			var err error
			parts[i], err = canonical(item, depth+1)
			if err != nil {
				return "", err
			}
		}
		return "[" + strings.Join(parts, ",") + "]", nil
	case map[string]any:
		if depth > 16 {
			return "", limitError
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return utf16Less(keys[i], keys[j]) })
		parts := make([]string, 0, len(v))
		for _, key := range keys {
			name, err := quote(key)
			if err != nil {
				return "", err
			}
			item, err := canonical(v[key], depth+1)
			if err != nil {
				return "", err
			}
			parts = append(parts, name+":"+item)
		}
		return "{" + strings.Join(parts, ",") + "}", nil
	default:
		return "", schemaError
	}
}

func canonicalWire(wire []byte) ([]byte, error) {
	value, err := parseWire(wire)
	if err != nil {
		return nil, err
	}
	text, err := canonical(value, 1)
	return []byte(text), err
}

func checkTimestamp(value string) error {
	if !timestampPattern.MatchString(value) || value[:4] == "0000" {
		return schemaError
	}
	_, err := time.Parse("2006-01-02T15:04:05.000000Z", value)
	if err != nil {
		return schemaError
	}
	return nil
}

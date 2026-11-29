// Package jsonutil decodes and canonically encodes JSON without floating-point conversion.
package jsonutil

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Decode accepts exactly one UTF-8 JSON value and preserves number literals.
func Decode(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("invalid UTF-8")
	}
	if !validUnicodeEscapes(data) {
		return nil, errors.New("unpaired Unicode surrogate escape")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var value any
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, errors.New("expected one JSON value")
	}
	return value, nil
}

// encoding/json replaces unpaired UTF-16 escapes. Reject them so that source
// text and contract strings cannot silently change during decoding.
func validUnicodeEscapes(data []byte) bool {
	inside := false
	for i := 0; i < len(data); i++ {
		if data[i] == '"' {
			inside = !inside
			continue
		}
		if !inside || data[i] != '\\' {
			continue
		}
		i++
		if i >= len(data) {
			return false
		}
		if data[i] != 'u' {
			continue
		}
		if i+4 >= len(data) {
			return false
		}
		unit, err := strconv.ParseUint(string(data[i+1:i+5]), 16, 16)
		if err != nil {
			return false
		}
		i += 4
		if unit >= 0xd800 && unit <= 0xdbff {
			if i+6 >= len(data) || data[i+1] != '\\' || data[i+2] != 'u' {
				return false
			}
			low, err := strconv.ParseUint(string(data[i+3:i+7]), 16, 16)
			if err != nil || low < 0xdc00 || low > 0xdfff {
				return false
			}
			i += 6
		} else if unit >= 0xdc00 && unit <= 0xdfff {
			return false
		}
	}
	return true
}

// Decimal writes a JSON number without exponent notation or redundant zeroes.
func Decimal(number string) (string, error) {
	negative := strings.HasPrefix(number, "-")
	number = strings.TrimPrefix(number, "-")
	exponent := 0
	if i := strings.IndexAny(number, "eE"); i >= 0 {
		var err error
		exponent, err = strconv.Atoi(number[i+1:])
		if err != nil {
			return "", err
		}
		number = number[:i]
	}
	parts := strings.SplitN(number, ".", 2)
	digits := parts[0]
	fraction := 0
	if len(parts) == 2 {
		digits += parts[1]
		fraction = len(parts[1])
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return "0", nil
	}
	if exponent < -int(^uint(0)>>1)+fraction || exponent > int(^uint(0)>>1)-len(digits) {
		return "", errors.New("number exponent is too large")
	}
	point := len(digits) + exponent - fraction
	var result string
	switch {
	case point <= 0:
		result = "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		result = digits + strings.Repeat("0", point-len(digits))
	default:
		result = digits[:point] + "." + digits[point:]
	}
	if strings.Contains(result, ".") {
		result = strings.TrimRight(strings.TrimRight(result, "0"), ".")
	}
	if negative {
		result = "-" + result
	}
	return result, nil
}

// Integer accepts any exact integral JSON number, including decimal/exponent notation.
func Integer(value any) (*big.Int, bool) {
	n, ok := value.(json.Number)
	if !ok {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(string(n))
	if !ok || !r.IsInt() {
		return nil, false
	}
	return new(big.Int).Set(r.Num()), true
}

// Canonical sorts object keys recursively and preserves array order.
func Canonical(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	parsed, err := Decode(encoded)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	var write func(any) error
	write = func(v any) error {
		switch v := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			out.WriteByte('{')
			for i, k := range keys {
				if i > 0 {
					out.WriteByte(',')
				}
				b, _ := json.Marshal(k)
				out.Write(b)
				out.WriteByte(':')
				if err := write(v[k]); err != nil {
					return err
				}
			}
			out.WriteByte('}')
		case []any:
			out.WriteByte('[')
			for i, item := range v {
				if i > 0 {
					out.WriteByte(',')
				}
				if err := write(item); err != nil {
					return err
				}
			}
			out.WriteByte(']')
		case json.Number:
			n, err := Decimal(string(v))
			if err != nil {
				return err
			}
			out.WriteString(n)
		default:
			b, err := json.Marshal(v)
			if err != nil {
				return err
			}
			out.Write(b)
		}
		return nil
	}
	if err := write(parsed); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

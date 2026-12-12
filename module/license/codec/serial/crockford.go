package serial

import (
	"encoding/base32"
	"strings"
)

var crockfordEncoding = base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ").WithPadding(base32.NoPadding)

// EncodeCode 将原始字节编码为 Crockford Base32，并按每 5 个字符用 "-" 分组。
func EncodeCode(raw []byte) string {
	s := crockfordEncoding.EncodeToString(raw)
	if len(s) <= 5 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + len(s)/5)
	for i := 0; i < len(s); i++ {
		if i > 0 && i%5 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// DecodeCode 规范化（去除空白与 "-"、转大写、将 I/L 映射为 1、O 映射为 0）后解码 Crockford Base32。
func DecodeCode(code string) ([]byte, error) {
	var b strings.Builder
	b.Grow(len(code))
	for i := 0; i < len(code); i++ {
		c := code[i]
		if c == '-' || c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		switch c {
		case 'I', 'L':
			c = '1'
		case 'O':
			c = '0'
		}
		b.WriteByte(c)
	}
	return crockfordEncoding.DecodeString(b.String())
}

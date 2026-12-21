package myutf8

import (
	"unicode/utf8"
)

func ValidRune(r rune) bool {
	if r <= utf8.MaxRune && r >= 0 {
		if r < 0xD800 || r > 0xDFFF {
			return true
		}
	}

	return false
}

func RuneLen(r rune) int {
	if !ValidRune(r) {
		return -1
	}

	if r <= 0x007F {
		return 1
	} else if r <= 0x07FF {
		return 2
	} else if r <= 0xFFFF {
		return 3
	} else {
		return 4
	}

}

func EncodeRune(p []byte, r rune) (int, bool) {

	if r < 0 || r > 1114111 {
		return 0, false
	}

	rLen := 0

	if r <= 0x007F {
		rLen = 1
	} else if r <= 0x07FF {
		rLen = 2
	} else if r <= 0xFFFF {
		rLen = 3
	} else {
		rLen = 4
	}

	if len(p) < rLen {
		return 0, false
	}

	switch rLen {
	case 1:
		p[0] = byte(r & 0xFF)
		return 1, true
	case 2:
		p[0] = byte(0b11000000 + (((r >> 8) & 0b0111) << 2) + ((r & 0xF0) >> 6))
		p[1] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 2, true
	case 3:
		p[0] = byte(0b11100000 + ((r & 0xF000) >> 12))
		p[1] = byte(0b10000000 + ((r & 0xF00) >> 6) + ((r & 0xF0) >> 6))
		p[2] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 3, true
	case 4:
		p[0] = byte(0b11110000 + ((r >> 20) << 2) + ((r & 0xF0000) >> 18))
		p[1] = byte(0b10000000 + (((r >> 16) & 11) << 4) + ((r >> 12) & 0xF))
		p[2] = byte(0b10000000 + ((r & 0xF00) >> 6) + ((r & 0xF0) >> 6))
		p[3] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 4, true
	}

	return 0, false
}

func AppendRune(p []byte, r rune) []byte {
	if !ValidRune(r) {
		r = 0xFFFD
	}

	buf := make([]byte, 4)
	n, ok := EncodeRune(buf, r)
	if !ok {
		return p
	}
	return append(p, buf[:n]...)
}

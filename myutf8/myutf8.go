package main

import (
	"fmt"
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
	rLen := RuneLen(r)
	
	if len(p) < rLen {
		return 0, false
	}

	switch(rLen) {
	case 1:
		p[0] = byte(r & 0xFF )
		return 1, true
	case 2:
		p[0] = byte(0b11000000 + ((r >> 8) << 2) + ((r & 0xF0) >> 6))
		p[1] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 2, true
	case 3:
		p[0] = byte(0b11100000 + ((r & 0xF000) >> 12))
		p[1] = byte(0b10000000 + ((r & 0xF00) >> 6) + ((r & 0xF0) >> 6))
		p[2] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 3, true
	case 4:
		p[0] = byte(0b11110000 + ((r >> 20) << 2) + ((r & 0xF0000) >> 18))
		p[1] = byte(0b10000000 + (((r >> 16) & 11) << 4) + ((r>>12) & 0xF000))
		p[2] = byte(0b10000000 + ((r & 0xF00) >> 6) + ((r & 0xF0) >> 6))
		p[3] = byte(0b10000000 + (r & 0b110000) + (r & 0xF))
		return 4, true
	}

	return 0, false
}

func AppendedRune(p []byte, r rune) []byte {
	_, _ = EncodeRune(p, r)
	return p
}

func main() {
	buf1 := utf8.AppendRune(nil, 0x10000)
	buf2 := utf8.AppendRune([]byte("init"), 0x10000)
	fmt.Println(string(buf1))
	fmt.Println(string(buf2))

	// var buf [4]byte
	// var ans, b = EncodeRune(buf[:2], '日')
	// var buf2 [4]byte
	// var ans2 = utf8.EncodeRune(buf2[:2], '日')
	// fmt.Println(ans, b, buf)

	got, want := ValidRune(0xD800), utf8.ValidRune(0xD800)
	fmt.Println(got, want)
}

// x    y    z
// 1000 0100 0001
// 0000 0100 0000
// 100
// 1
// 11011001
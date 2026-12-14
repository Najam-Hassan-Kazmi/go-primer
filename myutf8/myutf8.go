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

func EncodedRune(p []byte, r rune) (int, bool) {
	len := RuneLen(r)
	
	if len(p) > len {
		return 0, false
	}

	switch(len) {
	case 1:
		p[0] = r
		return 1, true
	case 2:
		p[0] = 0b11000000 + (r >> 8) << 2 + r 
	}
}

// func AppendedRune(r rune) bool {

// }

func main() {
	got, want := RuneLen(utf8.RuneError), utf8.RuneLen(utf8.RuneError)
	fmt.Println(got, want)
}

w    x    y    z
0110 1000 0100 0001
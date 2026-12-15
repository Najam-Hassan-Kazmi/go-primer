package main

import (
	"fmt"
	"go-primer/myunicode"
)

func Index(s, substr string) int {
	subStrLen := len(substr)
	for i := range s {
		if subStrLen > len(s[i:]) {
			// fmt.Println(i, subStrLen, len(s[i:]), s[i:])
			break
		}
		if substr == s[i:i+subStrLen] {
			return i
		}
	}
	return -1
}

func HasPrefix(s, prefix string) bool {
	return Index(s, prefix) == 0
}

func Cut(s, sep string) (before, after string, found bool) {
	sepIndex := Index(s, sep)
	if sepIndex == -1 {
		return s, "", false
	}

	return s[:sepIndex], s[sepIndex+len(sep):], true
}

func Count(s, substr string) int {

	count := 0

	if substr == "" {
		return len(s) + 1
	}

	for i := 0; i < len(s); i++ {

		matchAt := Index(s[i:], substr)
		// fmt.Println(i, matchAt)
		if matchAt != -1 {
			i += matchAt
			count++
		}
	}

	return count
}

func IndexRune(s string, r rune) int {
	return Index(s, string(r))
}

func TrimSpace(s string) string {

	started := false
	ended := false

	for i := 0; i < len(s); i++ {
		if !myunicode.IsSpace(rune(s[i])) {
			started = true
			fmt.Println("Started", string(s[i]))
		}

		if !started {
			fmt.Println("Not Started", string(s[i]))
			if i+1 < len(s)+1 {
				s = s[i+1:]
			} else {
				return "empty"
			}
		}
	}

	fmt.Println("reached here 4")

	for i := len(s); i > 0 ; i-- {
		if !myunicode.IsSpace(rune(s[i-1])) {
			ended = true
		}

		if !ended {
			if i-2 >  s = s[:i-2]
		}
	}

	return s
}

// func ToLower(s string) string

// func Repeat(s string, count int) (string, bool)

func main() {
	fmt.Println(TrimSpace(" \t\n Hello, Gophers \n\t\r\n"))
}

// count = 0
// i = 0
// matchAt = 2

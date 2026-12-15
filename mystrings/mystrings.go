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
		}

		if !started {
			if i+1 < len(s)+1 {
				s = s[i+1:]
				i--
			} else {
				return "empty"
			}
		}
	}

	fmt.Println("reached here 4")

	for i := len(s) - 1; i > 0; i-- {

		if !myunicode.IsSpace(rune(s[i-1])) {
			ended = true
		}

		if !ended {
			s = s[:i]
		}
	}

	return s
}

func ToLower(s string) string {

	result := ""

	for i := range s {
		if myunicode.IsUpper(rune(s[i])) {
			result += string(s[i] + 32)
		} else {
			result += string(s[i])
		}
	}

	return result
}

func Repeat(s string, count int) (string, bool) {
	result := ""

	if count < 0 {
		return result, false
	}

	for range count {
		result += s
	}

	return result, true
}

func main() {
	result, b := Repeat("na", -10)
	fmt.Println("ba"+result, b)
}

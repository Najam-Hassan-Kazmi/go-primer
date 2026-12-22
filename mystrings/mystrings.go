package mystrings

import (
	"goprimer/myunicode"
)

func Index(s, substr string) int {
	subStrLen := len(substr)

	if substr == "" {
		return 0
	}

	for i := 0; i < len(s); i++ {
		if subStrLen > len(s[i:]) {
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
		for range s {
			count++
		}
		return count + 1
	}

	for i := 0; i < len(s); i++ {

		matchAt := Index(s[i:], substr)
		if matchAt != -1 {
			i += matchAt + len(substr) - 1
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

	for i := len(s) - 1; i > 0; i-- {

		if !myunicode.IsSpace(rune(s[i])) {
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

	for _, r := range s {

		if myunicode.IsUpper(r) {
			r = r + 32
		}

		result += string(r)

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

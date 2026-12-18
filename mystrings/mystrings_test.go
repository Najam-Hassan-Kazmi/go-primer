package mystrings

import (
	"testing"
)

func TestIndex(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected int
	}{
		{"found at start", "hello", "he", 0},
		{"found in middle", "hello", "ll", 2},
		{"found at end", "hello", "lo", 3},
		{"not found", "hello", "xyz", -1},
		{"empty substr", "hello", "", 0},
		{"empty string", "", "", 0},
		{"empty string non-empty substr", "", "a", -1},
		{"exact match", "abc", "abc", 0},
		{"substr longer than s", "ab", "abc", -1},
		{"repeated chars", "aaa", "aa", 0},
		{"unicode", "héllo", "é", 1},
		{"invalid utf8 found", "a\xffb", "\xff", 1},
		{"invalid utf8 not found", "a\xffb", "\xfe", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Index(tt.s, tt.substr)
			if got != tt.expected {
				t.Errorf("Index(%q, %q) = %d, want %d", tt.s, tt.substr, got, tt.expected)
			}
		})
	}
}

func TestHasPrefix(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		prefix   string
		expected bool
	}{
		{"true prefix", "hello", "he", true},
		{"full match", "hello", "hello", true},
		{"false prefix", "hello", "lo", false},
		{"empty prefix", "hello", "", true},
		{"empty string empty prefix", "", "", true},
		{"empty string non-empty prefix", "", "a", false},
		{"prefix longer", "he", "hello", false},
		{"invalid utf8 prefix", "\xffabc", "\xff", true},
		{"invalid utf8 no match", "\xffabc", "\xfe", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasPrefix(tt.s, tt.prefix)
			if got != tt.expected {
				t.Errorf("HasPrefix(%q, %q) = %v, want %v", tt.s, tt.prefix, got, tt.expected)
			}
		})
	}
}

func TestCut(t *testing.T) {
	tests := []struct {
		name       string
		s          string
		sep        string
		wantBefore string
		wantAfter  string
		wantFound  bool
	}{
		{"sep found", "hello-world", "-", "hello", "world", true},
		{"sep not found", "hello", "-", "hello", "", false},
		{"sep at start", "-hello", "-", "", "hello", true},
		{"sep at end", "hello-", "-", "hello", "", true},
		{"multiple seps", "a-b-c", "-", "a", "b-c", true},
		{"empty sep", "hello", "", "", "hello", true},
		{"empty s", "", "-", "", "", false},
		{"invalid utf8 sep", "a\xffb\xffc", "\xff", "a", "b\xffc", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before, after, found := Cut(tt.s, tt.sep)
			if before != tt.wantBefore || after != tt.wantAfter || found != tt.wantFound {
				t.Errorf("Cut(%q, %q) = (%q, %q, %v), want (%q, %q, %v)",
					tt.s, tt.sep, before, after, found,
					tt.wantBefore, tt.wantAfter, tt.wantFound)
			}
		})
	}
}

func TestCount(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		substr   string
		expected int
	}{
		{"single occurrence", "hello", "l", 2},
		{"multiple occurrences", "banana", "an", 2},
		{"no occurrence", "hello", "xyz", 0},
		{"empty substr", "hello", "", 6},
		{"empty string empty substr", "", "", 1},
		{"empty string", "", "a", 0},
		{"non-overlapping", "aaa", "aa", 1},
		{"full match", "abc", "abc", 1},
		{"invalid utf8", "a\xffb\xffc", "\xff", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Count(tt.s, tt.substr)
			if got != tt.expected {
				t.Errorf("Count(%q, %q) = %d, want %d", tt.s, tt.substr, got, tt.expected)
			}
		})
	}
}

func TestIndexRune(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		r        rune
		expected int
	}{
		{"found", "hello", 'l', 2},
		{"found at start", "hello", 'h', 0},
		{"not found", "hello", 'z', -1},
		{"empty string", "", 'a', -1},
		{"unicode rune", "héllo", 'é', 1},
		{"U+FFFD in invalid utf8", "a\xffb", '\uFFFD', 1},
		{"U+FFFD at start of truncated", "\xe6\x97", '\uFFFD', 0},
		{"U+FFFD not in valid string", "hello", '\uFFFD', -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IndexRune(tt.s, tt.r)
			if got != tt.expected {
				t.Errorf("IndexRune(%q, %q) = %d, want %d", tt.s, tt.r, got, tt.expected)
			}
		})
	}
}

func TestRangeInvalidUTF8(t *testing.T) {
	type rv struct {
		index int
		r     rune
	}

	tests := []struct {
		name string
		s    string
		want []rv
	}{
		{
			name: "a\\xffb",
			s:    "a\xffb",
			want: []rv{{0, 'a'}, {1, '\uFFFD'}, {2, 'b'}},
		},
		{
			name: "truncated 2-byte",
			s:    "\xe6\x97",
			want: []rv{{0, '\uFFFD'}},
		},
		{
			name: "valid with bad byte",
			s:    "é\xffé",
			want: []rv{{0, 'é'}, {2, '\uFFFD'}, {3, 'é'}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []rv
			for i, r := range tt.s {
				got = append(got, rv{i, r})
			}
			if len(got) != len(tt.want) {
				t.Fatalf("range produced %d runes, want %d: %+v", len(got), len(tt.want), got)
			}
			for j := range tt.want {
				if got[j] != tt.want[j] {
					t.Errorf("range[%d] = {%d, %q}, want {%d, %q}",
						j, got[j].index, got[j].r, tt.want[j].index, tt.want[j].r)
				}
			}
		})
	}
}

func TestTrimSpace(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected string
	}{
		{"no spaces", "hello", "hello"},
		{"leading spaces", "   hello", "hello"},
		{"trailing spaces", "hello   ", "hello"},
		{"both sides", "  hello  ", "hello"},
		{"tabs and newlines", "\t\nhello\r\n", "hello"},
		{"only spaces", "   ", ""},
		{"empty string", "", ""},
		{"inner spaces preserved", "  he llo  ", "he llo"},
		{"spec example", "  hi  there \n", "hi  there"},
		{"nbsp not trimmed", "\u00A0hi\u00A0", "\u00A0hi\u00A0"},
		{"single space", " ", ""},
		{"single char", "a", "a"},
		{"leading space single", " a", "a"},
		{"trailing space single", "a ", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TrimSpace(tt.s)
			if got != tt.expected {
				t.Errorf("TrimSpace(%q) = %q, want %q", tt.s, got, tt.expected)
			}
		})
	}
}

func TestToLower(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected string
	}{
		{"all upper", "HELLO", "hello"},
		{"all lower", "hello", "hello"},
		{"mixed", "HeLLo", "hello"},
		{"with digits", "ABC123", "abc123"},
		{"with punctuation", "Hello, World!", "hello, world!"},
		{"empty", "", ""},
		{"spec example gopher", "Gopher", "gopher"},
		{"non-ascii unchanged", "HÉLLO", "hÉllo"},
		{"invalid byte unchanged", "a\xffb", "a\xffb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToLower(tt.s)
			if got != tt.expected {
				t.Errorf("ToLower(%q) = %q, want %q", tt.s, got, tt.expected)
			}
		})
	}
}

func TestRepeat(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		count   int
		wantStr string
		wantOK  bool
	}{
		{"count 3", "ab", 3, "ababab", true},
		{"count 0", "ab", 0, "", true},
		{"count 1", "ab", 1, "ab", true},
		{"negative count", "ab", -1, "", false},
		{"empty string", "", 5, "", true},
		{"empty string zero", "", 0, "", true},
		{"empty string negative", "", -1, "", false},
		{"spec example", "na", 2, "nana", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStr, gotOK := Repeat(tt.s, tt.count)
			if gotStr != tt.wantStr || gotOK != tt.wantOK {
				t.Errorf("Repeat(%q, %d) = (%q, %v), want (%q, %v)",
					tt.s, tt.count, gotStr, gotOK, tt.wantStr, tt.wantOK)
			}
		})
	}
}

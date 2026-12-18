package myunicode

import "testing"

func TestIsDigit(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'0', true}, {'5', true}, {'9', true},
		{'/', false}, {':', false},
		{'a', false}, {'Z', false},
		{' ', false}, {0, false},
		{0x80, false}, {0x00E9, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsDigit(tt.r); got != tt.expected {
			t.Errorf("IsDigit(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsLetter(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'a', true}, {'z', true}, {'A', true}, {'Z', true},
		{'0', false}, {' ', false}, {'!', false},
		{'@', false}, {'[', false}, {'`', false}, {'{', false},
		{0x80, false}, {0x00E9, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsLetter(tt.r); got != tt.expected {
			t.Errorf("IsLetter(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsSpace(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{' ', true}, {'\t', true}, {'\n', true},
		{'\r', true}, {'\v', true}, {'\f', true},
		{'a', false}, {'0', false}, {'!', false},
		{0x80, false}, {0x00A0, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsSpace(tt.r); got != tt.expected {
			t.Errorf("IsSpace(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsUpper(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'A', true}, {'Z', true}, {'M', true},
		{'a', false}, {'z', false}, {'0', false}, {'!', false},
		{0x80, false}, {0x00C9, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsUpper(tt.r); got != tt.expected {
			t.Errorf("IsUpper(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsLower(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'a', true}, {'z', true}, {'m', true},
		{'A', false}, {'Z', false}, {'0', false}, {'!', false},
		{0x80, false}, {0x00E9, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsLower(tt.r); got != tt.expected {
			t.Errorf("IsLower(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsPunct(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{'.', true}, {'+', true}, {'!', true}, {',', true}, {'@', true}, {'[', true},
		{'a', false}, {'Z', false}, {'0', false}, {'9', false},
		{' ', false},
		{0, false}, {0x00A1, false}, {0x80, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsPunct(tt.r); got != tt.expected {
			t.Errorf("IsPunct(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestIsControl(t *testing.T) {
	tests := []struct {
		r        rune
		expected bool
	}{
		{0, true}, {1, true}, {31, true}, {127, true},
		{32, false}, {'a', false}, {' ', false},
		{128, false}, {0x80, false}, {-1, false},
	}

	for _, tt := range tests {
		if got := IsControl(tt.r); got != tt.expected {
			t.Errorf("IsControl(%q) = %v, want %v", tt.r, got, tt.expected)
		}
	}
}

func TestToUpper(t *testing.T) {
	tests := []struct {
		r        rune
		expected rune
	}{
		{'a', 'A'}, {'z', 'Z'}, {'m', 'M'},
		{'A', 'A'}, {'Z', 'Z'},
		{'0', '0'}, {' ', ' '}, {'!', '!'},
		{0x00E9, 0x00E9}, {0x80, 0x80}, {-1, -1},
	}

	for _, tt := range tests {
		if got := ToUpper(tt.r); got != tt.expected {
			t.Errorf("ToUpper(%q) = %q, want %q", tt.r, got, tt.expected)
		}
	}
}

func TestToLower(t *testing.T) {
	tests := []struct {
		r        rune
		expected rune
	}{
		{'A', 'a'}, {'Z', 'z'}, {'M', 'm'},
		{'a', 'a'}, {'z', 'z'},
		{'0', '0'}, {' ', ' '}, {'!', '!'},
		{0x00C9, 0x00C9}, {0x80, 0x80}, {-1, -1},
	}

	for _, tt := range tests {
		if got := ToLower(tt.r); got != tt.expected {
			t.Errorf("ToLower(%q) = %q, want %q", tt.r, got, tt.expected)
		}
	}
}

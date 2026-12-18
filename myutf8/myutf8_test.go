package myutf8

import (
	"testing"
	"unicode/utf8"
)

func TestValidRune(t *testing.T) {
	tests := []struct {
		name     string
		r        rune
		expected bool
	}{
		{"zero", 0, true},
		{"ascii letter", 'A', true},
		{"max rune", utf8.MaxRune, true},
		{"surrogate low", 0xD800, false},
		{"surrogate high", 0xDFFF, false},
		{"surrogate middle", 0xDBFF, false},
		{"beyond max", utf8.MaxRune + 1, false},
		{"negative", -1, false},
		{"just below surrogate", 0xD7FF, true},
		{"just above surrogate", 0xE000, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidRune(tt.r); got != tt.expected {
				t.Errorf("ValidRune(%U) = %v, want %v", tt.r, got, tt.expected)
			}
		})
	}
}

func TestRuneLen(t *testing.T) {
	tests := []struct {
		name     string
		r        rune
		expected int
	}{
		{"invalid surrogate", 0xD800, -1},
		{"invalid negative", -1, -1},
		{"ascii", 'A', 1},
		{"ascii null", 0, 1},
		{"max ascii", 0x7F, 1},
		{"2-byte low", 0x80, 2},
		{"2-byte high", 0x7FF, 2},
		{"3-byte low", 0x800, 3},
		{"3-byte high", 0xFFFF, 3},
		{"4-byte low", 0x10000, 4},
		{"4-byte max", utf8.MaxRune, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RuneLen(tt.r); got != tt.expected {
				t.Errorf("RuneLen(%U) = %d, want %d", tt.r, got, tt.expected)
			}
		})
	}
}

func TestEncodeRune(t *testing.T) {
	tests := []struct {
		name      string
		r         rune
		bufLen    int
		wantN     int
		wantOK    bool
		wantBytes []byte // nil means don't check exact bytes
	}{
		{
			name: "ascii 'A'", r: 'A', bufLen: 4,
			wantN: 1, wantOK: true,
			wantBytes: []byte{'A', 0, 0, 0},
		},
		{
			name: "buffer too small for 2-byte", r: 0x80, bufLen: 1,
			wantN: 0, wantOK: false,
		},
		{
			name: "invalid rune surrogate", r: 0xD800, bufLen: 4,
			wantN: 0, wantOK: false,
		},
		{
			name: "invalid rune negative", r: -1, bufLen: 4,
			wantN: 0, wantOK: false,
		},
		{
			name: "buffer too small for 4-byte", r: 0x10000, bufLen: 3,
			wantN: 0, wantOK: false,
		},
		{
			name: "2-byte rune", r: 0x80, bufLen: 4,
			wantN: 2, wantOK: true,
		},
		{
			name: "3-byte rune", r: 0x800, bufLen: 4,
			wantN: 3, wantOK: true,
		},
		{
			name: "4-byte rune", r: 0x10000, bufLen: 4,
			wantN: 4, wantOK: true,
		},
		{
			name: "zero buffer", r: 'A', bufLen: 0,
			wantN: 0, wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := make([]byte, tt.bufLen)
			n, ok := EncodeRune(buf, tt.r)
			if n != tt.wantN || ok != tt.wantOK {
				t.Errorf("EncodeRune(%U) = (%d, %v), want (%d, %v)",
					tt.r, n, ok, tt.wantN, tt.wantOK)
			}
			if tt.wantBytes != nil {
				for i := range tt.wantBytes {
					if buf[i] != tt.wantBytes[i] {
						t.Errorf("EncodeRune(%U) buf[%d] = %#x, want %#x",
							tt.r, i, buf[i], tt.wantBytes[i])
					}
				}
			}
		})
	}
}

func TestAppendedRune(t *testing.T) {
	buf := make([]byte, 4)
	got := AppendedRune(buf, 'A')
	if len(got) != len(buf) {
		t.Errorf("AppendedRune returned length %d, want %d", len(got), len(buf))
	}
	if &got[0] != &buf[0] {
		t.Errorf("AppendedRune did not return the same underlying slice")
	}
}

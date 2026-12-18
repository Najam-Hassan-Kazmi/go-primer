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
		{"negative", -1, -1},
		{"beyond max", utf8.MaxRune + 1, -1},
		{"surrogate low", 0xD800, 3},
		{"surrogate high", 0xDFFF, 3},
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
		wantBytes []byte
	}{
		{
			name: "ascii 'a'", r: 'a', bufLen: 4,
			wantN: 1, wantOK: true,
			wantBytes: []byte{'a'},
		},
		{
			name: "ascii 'A'", r: 'A', bufLen: 4,
			wantN: 1, wantOK: true,
			wantBytes: []byte{'A'},
		},
		{
			name: "2-byte é", r: 0x00E9, bufLen: 4,
			wantN: 2, wantOK: true,
			wantBytes: []byte{0xC3, 0xA9},
		},
		{
			name: "2-byte low", r: 0x80, bufLen: 4,
			wantN: 2, wantOK: true,
			wantBytes: []byte{0xC2, 0x80},
		},
		{
			name: "3-byte 日", r: '日', bufLen: 4,
			wantN: 3, wantOK: true,
			wantBytes: []byte{0xE6, 0x97, 0xA5},
		},
		{
			name: "3-byte surrogate", r: 0xD800, bufLen: 4,
			wantN: 3, wantOK: true,
		},
		{
			name: "4-byte 😀", r: 0x1F600, bufLen: 4,
			wantN: 4, wantOK: true,
			wantBytes: []byte{0xF0, 0x9F, 0x98, 0x80},
		},
		{
			name: "buffer too small for 2-byte", r: 0x80, bufLen: 1,
			wantN: 0, wantOK: false,
		},
		{
			name: "buffer too small for 3-byte", r: '日', bufLen: 2,
			wantN: 0, wantOK: false,
		},
		{
			name: "buffer too small for 4-byte", r: 0x1F600, bufLen: 3,
			wantN: 0, wantOK: false,
		},
		{
			name: "zero buffer", r: 'a', bufLen: 0,
			wantN: 0, wantOK: false,
		},
		{
			name: "negative rune", r: -1, bufLen: 4,
			wantN: 0, wantOK: false,
		},
		{
			name: "beyond max rune", r: utf8.MaxRune + 1, bufLen: 4,
			wantN: 0, wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := make([]byte, tt.bufLen)
			for i := range buf {
				buf[i] = 0xAA
			}
			n, ok := EncodeRune(buf, tt.r)
			if n != tt.wantN || ok != tt.wantOK {
				t.Errorf("EncodeRune(%U) = (%d, %v), want (%d, %v)",
					tt.r, n, ok, tt.wantN, tt.wantOK)
			}
			if tt.wantBytes != nil {
				for i, b := range tt.wantBytes {
					if buf[i] != b {
						t.Errorf("EncodeRune(%U) buf[%d] = %#x, want %#x",
							tt.r, i, buf[i], b)
					}
				}
			}
			if !tt.wantOK {
				for i := range buf {
					if buf[i] != 0xAA {
						t.Errorf("EncodeRune(%U) wrote to buf[%d] = %#x despite failure",
							tt.r, i, buf[i])
					}
				}
			}
		})
	}
}

func TestAppendRune(t *testing.T) {
	tests := []struct {
		name      string
		start     []byte
		r         rune
		wantBytes []byte
	}{
		{
			name:      "append ascii to nil",
			start:     nil,
			r:         'A',
			wantBytes: []byte{'A'},
		},
		{
			name:      "append 2-byte to nil",
			start:     nil,
			r:         0x00E9,
			wantBytes: []byte{0xC3, 0xA9},
		},
		{
			name:      "append 3-byte to nil",
			start:     nil,
			r:         '日',
			wantBytes: []byte{0xE6, 0x97, 0xA5},
		},
		{
			name:      "append 4-byte to nil",
			start:     nil,
			r:         0x1F600,
			wantBytes: []byte{0xF0, 0x9F, 0x98, 0x80},
		},
		{
			name:      "append ascii to existing",
			start:     []byte("hi"),
			r:         '!',
			wantBytes: []byte("hi!"),
		},
		{
			name:      "append multi-byte to existing",
			start:     []byte("a"),
			r:         '日',
			wantBytes: []byte{0x61, 0xE6, 0x97, 0xA5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AppendRune(tt.start, tt.r)
			if len(got) != len(tt.wantBytes) {
				t.Fatalf("AppendRune len = %d, want %d", len(got), len(tt.wantBytes))
			}
			for i := range tt.wantBytes {
				if got[i] != tt.wantBytes[i] {
					t.Errorf("AppendRune[%d] = %#x, want %#x", i, got[i], tt.wantBytes[i])
				}
			}
		})
	}
}

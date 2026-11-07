package mybits

import (
	"math/bits"
	"testing"
)

func TestOnesCount32(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		expected int
	}{
		{
			name:     "zero",
			input:    0,
			expected: bits.OnesCount32(0),
		},
		{
			name:     "random-1",
			input:    200,
			expected: bits.OnesCount32(200),
		},
		{
			name:     "random-2",
			input:    734,
			expected: bits.OnesCount32(734),
		},
		{
			name:     "limit",
			input:    4294967295,
			expected: bits.OnesCount32(4294967295),
		},
	}

	for _, test := range tests {
		if OnesCount32(test.input) != test.expected {
			t.Errorf("%s\nwant: %d\ngot: %d\n", test.name, test.expected, OnesCount32(test.input))
			// } else {
			// 	fmt.Printf("\033[32mPASS\033[0m %s\n", test.name)
		}
	}
}

func TestLen32(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		expected int
	}{
		{
			name:     "zero",
			input:    0,
			expected: bits.Len32(0),
		},
		{
			name:     "limit",
			input:    4_294_967_295,
			expected: bits.Len32(4_294_967_295),
		},
		{
			name:     "random-1",
			input:    65,
			expected: bits.Len32(65),
		},
		{
			name:     "random-2",
			input:    0b0000111100001111,
			expected: bits.Len32(0b0000111100001111),
		},
	}

	for _, test := range tests {
		if test.expected != Len32(test.input) {
			t.Errorf("%s\nwant: %d\ngot: %d", test.name, test.expected, Len32(test.input))
			// } else {
			// 	fmt.Printf("\033[32mPASS\033[0m %s\n", test.name)
		}
	}
}

func TestRotateLeft32(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		by       int
		expected uint32
	}{
		{
			name:     "zero",
			input:    0,
			by:       2,
			expected: bits.RotateLeft32(0, 2),
		},
		{
			name:     "move-by-zero",
			input:    110,
			by:       0,
			expected: bits.RotateLeft32(110, 0),
		},
		{
			name:     "large-move-by",
			input:    110,
			by:       33,
			expected: bits.RotateLeft32(110, 33),
		},
		{
			name:     "negative-rotate",
			input:    987655,
			by:       -22,
			expected: bits.RotateLeft32(987655, -22),
		},
		{
			name:     "random-1",
			input:    3497544,
			by:       14,
			expected: bits.RotateLeft32(3497544, 14),
		},
		{
			name:     "random-2",
			input:    987655,
			by:       22,
			expected: bits.RotateLeft32(987655, 22),
		},
	}

	for _, test := range tests {
		if test.expected != RotateLeft32(test.input, test.by) {
			t.Errorf("%s\nwant: %b\ngot: %b", test.name, test.expected, RotateLeft32(test.input, test.by))
			// } else {
			// 	fmt.Printf("\033[32mPASS\033[0m %s\n", test.name)
		}
	}
}

func TestReverse32(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		expected uint32
	}{
		{
			name:     "zero",
			input:    0,
			expected: bits.Reverse32(0),
		},
		{
			name:     "limit",
			input:    4_294_967_295,
			expected: bits.Reverse32(4_294_967_295),
		},
		{
			name:     "random-1",
			input:    214556,
			expected: bits.Reverse32(214556),
		},
		{
			name:     "random-2",
			input:    8765765,
			expected: bits.Reverse32(8765765),
		},
		{
			name:     "random-3",
			input:    0b11111111111111111111,
			expected: bits.Reverse32(0b11111111111111111111),
		},
	}

	for _, test := range tests {
		if test.expected != Reverse32(test.input) {
			t.Errorf("%s\nwant: %b\ngot: %b", test.name, test.expected, Reverse32(test.input))
			// } else {
			// 	fmt.Printf("\033[32mPASS\033[0m %s\n", test.name)
		}
	}
}

func TestReverseBytes32(t *testing.T) {
	tests := []struct {
		name     string
		input    uint32
		expected uint32
	}{
		{
			name:     "zero",
			input:    0,
			expected: bits.ReverseBytes32(0),
		},
		{
			name:     "limit",
			input:    4_294_967_295,
			expected: bits.ReverseBytes32(4_294_967_295),
		},
		{
			name:     "random-1",
			input:    214556,
			expected: bits.ReverseBytes32(214556),
		},
		{
			name:     "random-2",
			input:    8765765,
			expected: bits.ReverseBytes32(8765765),
		},
		{
			name:     "random-3",
			input:    0b11111111111111111111,
			expected: bits.ReverseBytes32(0b11111111111111111111),
		},
	}

	for _, test := range tests {
		if test.expected != ReverseBytes32(test.input) {
			t.Errorf("%s\nwant: %b\ngot: %b", test.name, test.expected, ReverseBytes32(test.input))
			// } else {
			// 	fmt.Printf("\033[32mPASS\033[0m %s\n", test.name)
		}
	}
}

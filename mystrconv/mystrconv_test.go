package mystrconv

import (
	"strconv"
	"testing"
)

func TestFormatUint(t *testing.T) {
	tests := []struct {
		name         string
		value        uint64
		base         int
		expected     string
		expectedBool bool
	}{
		{
			name:         "test 1: invalid base",
			value:        uint64(255),
			base:         1,
			expectedBool: false,
		},
		{
			name:         "test 2: random-1",
			value:        uint64(144),
			base:         16,
			expectedBool: true,
		},
		{
			name:         "test 3: zero case",
			value:        uint64(0),
			base:         10,
			expectedBool: true,
		},
		{
			name:         "test 4: limit",
			value:        uint64(18_446_744_073_709_551_615),
			base:         32,
			expectedBool: true,
		},
		{
			name:         "test 6: random-2",
			value:        uint64(21312093),
			base:         36,
			expectedBool: true,
		},
	}

	for _, test := range tests {

		result := ""
		ok := false
		if test.base < 2 || test.base > 36 {
			result = ""
		} else {
			test.expected = strconv.FormatUint(test.value, test.base)
			result, ok = FormatUint(test.value, test.base)
		}

		if result != test.expected || ok != test.expectedBool {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %s, %v\ngot: %s, %v\n", test.name, test.expected, test.expectedBool, result, ok)
		}
	}

}

func TestFormatInt(t *testing.T) {
	tests := []struct {
		name     string
		input    int64
		base     int
		expected string
		ok       bool
	}{
		{
			name:  "zero",
			input: 0,
			base:  12,
			ok:    true,
		},
		{
			name:  "too-small-base",
			input: 35464658768,
			base:  1,
			ok:    false,
		},
		{
			name:  "too-large-base",
			input: 35464658768,
			base:  41,
			ok:    false,
		},
		{
			name:  "random-1",
			input: 35464658768,
			base:  23,
			ok:    true,
		},
		{
			name:  "too-small-base",
			input: 8472476384628346782,
			base:  10,
			ok:    true,
		},
	}

	for _, test := range tests {
		result := ""
		resultBool := false
		if test.base < 2 || test.base > 36 {
			result = ""
		} else {
			test.expected = strconv.FormatInt(test.input, test.base)
			result, resultBool = FormatInt(test.input, test.base)
		}
		if result != test.expected || resultBool != test.ok {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %s, %v\ngot: %s, %v", test.name, test.expected, test.ok, result, resultBool)
		}
	}
}

func TestParseUint(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		base    int
		bitSize int
		ok      bool
	}{
		{
			name:    "zero",
			input:   "",
			base:    23,
			bitSize: 64,
			ok:      false,
		},
		{
			name:    "invalid-base",
			input:   "n2f94f24ufh82",
			base:    0,
			bitSize: 64,
			ok:      false,
		},
		{
			name:    "invalid-bit-size",
			input:   "n2f94f24ufh82",
			base:    23,
			bitSize: 1,
			ok:      false,
		},
		{
			name:    "zero-bit-size",
			input:   "n2f94f24ufh82",
			base:    23,
			bitSize: 0,
			ok:      true,
		},
		{
			name:    "invalid-input",
			input:   "1_000",
			base:    23,
			bitSize: 64,
		},
		{
			name:    "signed-input",
			input:   "-35",
			base:    23,
			bitSize: 64,
		},
		{
			name:    "value-larger-than-bit-size",
			input:   "FFFFF",
			base:    10,
			bitSize: 8,
		},
		{
			name:    "random-1",
			input:   "42",
			base:    10,
			bitSize: 32,
		},
		{
			name:    "random-2",
			input:   "42",
			base:    12,
			bitSize: 64,
		},
		{
			name:    "random-3",
			input:   "HelloGopher",
			base:    23,
			bitSize: 64,
		},
	}

	for _, test := range tests {
		ok := true
		result, resultBool := ParseUint(test.input, test.base, test.bitSize)
		expected, err := strconv.ParseUint(test.input, test.base, test.bitSize)
		if err != nil {
			ok = false
		}

		if expected != result || ok != resultBool {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %d, %v\ngot: %d, %v", test.name, expected, ok, result, resultBool)
		}
	}
}

func TestAtoi(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "invalid-input",
			input: "12,213",
		},
		{
			name:  "random-1",
			input: "+87326",
		},
		{
			name:  "random-2",
			input: "-90392",
		},
		{
			name:  "random-3",
			input: "7777777777777777",
		},
		{
			name:  "random-4",
			input: "-00",
		},
		{
			name:  "zero",
			input: "0",
		},
	}

	for _, test := range tests {
		ok := true
		result, resultBool := Atoi(test.input)
		expected, err := strconv.Atoi(test.input)
		if err != nil {
			ok = false
		}

		if result != expected || resultBool != ok {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %d, %v\ngot: %d, %v", test.name, expected, ok, result, resultBool)
		}
	}
}

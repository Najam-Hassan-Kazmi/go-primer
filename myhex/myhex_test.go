package myhex

import (
	"encoding/hex"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name:  "empty",
			input: []byte{},
			// expected: hex.Encode(make([]byte, hex.EncodedLen(len([]byte{}))), []byte{}),
		},
		{
			name:  "nil",
			input: nil,
			// expected: hex.Encode(nil, nil),
		},
		{
			name:     "random-1",
			input:    []byte("Hello Gopher!"),
			expected: make([]byte, hex.EncodedLen(len([]byte("Hello Gopher!")))),
		}, {
			name:     "random-2",
			input:    []byte{0xDE, 0xAD},
			expected: make([]byte, hex.EncodedLen(len([]byte{0xDE, 0xAD}))),
		}}

	for _, test := range tests {
		correct := true
		hex.Encode(test.expected, test.input)
		for i, b := range Encode(test.input) {
			if test.expected[i] == b {
				continue
			} else {
				correct = false
			}
		}

		if !correct {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %s\ngot: %s", test.name, test.expected, Encode(test.input))
		}

	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
		ok       bool
	}{
		{
			name:  "zero",
			input: []byte{},
		},
		{
			name:  "nil",
			input: nil,
		},
		{
			name:     "invalid",
			input:    []byte("abc"),
			expected: make([]byte, hex.EncodedLen(len([]byte("abc")))),
		},
		{
			name:     "random-1",
			input:    []byte("48656c6c6f20476f7068657221"),
			expected: make([]byte, hex.EncodedLen(len([]byte("48656c6c6f20476f7068657221")))),
		},
		{
			name:     "random-2",
			input:    []byte("dead"),
			expected: make([]byte, hex.EncodedLen(len([]byte("dead")))),
		},
	}

	for _, test := range tests {
		correct := true

		_, err := hex.Decode(test.expected, test.input)
		if err != nil {
			test.ok = false
		} else {
			test.ok = true
		}

		result, resultBool := Decode(test.input)

		for i, b := range result {
			if test.expected[i] == b && test.ok == resultBool {
				continue
			} else {
				correct = false
			}
		}

		if !correct {
			// 	t.Errorf("\033[32mPASS\033[0m %s\n", test.name)
			// } else {
			t.Errorf("%s\nwant: %s, %v\ngot: %s, %v", test.name, test.expected, test.ok, result, resultBool)
		}
	}
}

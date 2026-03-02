package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "watup",
			expected: []string{"watup"},
		},
		{
			input:    "this is a test sentence!",
			expected: []string{"this", "is", "a", "test", "sentence!"},
		},
		{
			input:    "  ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		for i := range actual {
			if len(actual[i]) != len(c.expected[i]) {
				t.Errorf("object lengths don't match!")
			}

			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("%s from attempt and %s from expected do not match", word, expectedWord)
			}
		}
	}
}

// func TestHelpCommand(t *testing.T) {

// }

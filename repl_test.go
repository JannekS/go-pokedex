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
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    " Hello   wOrld ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "I love go!",
			expected: []string{"i", "love", "go!"},
		},
		{
			input:    "       ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Error testing input: %v -> the number of strings do not match.", c.input)
			return
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("There is a mismatch in the words %v and %v.", word, expectedWord)
				return
			}

		}
	}
}

package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "Hello World",
			expected: []string{"hello", "world"},
		},
		{
			// multiple spaces and surrounding whitespace
			input:    "  Hello   World  ",
			expected: []string{"hello", "world"},
		},
		{
			// empty input returns empty slice
			input:    "",
			expected: []string{},
		},
		{
			// single word
			input:    "Pikachu",
			expected: []string{"pikachu"},
		},
		{
			// tab-separated words
			input:    "Hello\tWorld",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Lenght Mismatch: \n expected: %v \n actual: %v", c.expected, actual)
			t.Fail()
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Words Mismatch: \n expected: %v \n actual: %v", expectedWord, word)
				t.Fail()
			}
		}
	}
}

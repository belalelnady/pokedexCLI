package main 

import "testing"

func TestCleanInput(t *testing.T){

	cases :=[]struct{
		input string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"}, 
		},
		{
                        input:    "hello world  ",
                        expected: []string{"hello", "world"},
		},
                {
                        input:    "helloworld",
                        expected: []string{"helloworld"},
                }, 
                {
                        input:    "hello world / s",
                        expected: []string{"hello", "world", "/", "s"},
                },   
                {
                        input:    "HellO WOrlD",
                        expected: []string{"hello", "world"},
                },
	}

	for _, c := range cases {

		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("diffrent length of output")
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			if word != expectedWord {

			t.Fatalf("word %d: expected %v, got %v", i, expectedWord, word)
			}
		}

	}

}

package main

import (
	"testing"
)

func TestFormatResult(t *testing.T) {
	tests := []struct {
		name     string
		flags    Flags
		result   Result
		filePath string
		expected string
	}{
		{
			name:     "all flags",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			result:   Result{Lines: 10, Words: 20, Bytes: 30},
			filePath: "test.txt",
			expected: " 10 20 30 test.txt",
		},
		{
			name:     "only lines",
			flags:    Flags{CountLines: true},
			result:   Result{Lines: 5},
			filePath: "test.txt",
			expected: " 5 test.txt",
		},
		{
			name:     "lines and words",
			flags:    Flags{CountLines: true, CountWords: true},
			result:   Result{Lines: 2, Words: 4},
			filePath: "test.txt",
			expected: " 2 4 test.txt",
		},
		{
			name:     "zero values",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			result:   Result{Lines: 0, Words: 0, Bytes: 0},
			filePath: "test.txt",
			expected: " 0 0 0 test.txt",
		},
		{
			name:     "stdin mode",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			result:   Result{Lines: 1, Words: 2, Bytes: 12},
			filePath: "",
			expected: " 1 2 12",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context := &Context{
				Flags:    &tt.flags,
				FilePath: tt.filePath,
				Result:   &tt.result,
			}

			actual := formatResult(context)
			if actual != tt.expected {
				t.Errorf("formatResult() = %q, want %q", actual, tt.expected)
			}
		})
	}
}
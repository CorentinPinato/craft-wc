package main

import (
	"os"
	"path/filepath"
	"testing"
)

// openTestdata opens a fixture file from testdata/ and registers cleanup
func openTestdata(t *testing.T, name string) *os.File {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestCount(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		flags    Flags
		expected Result
	}{
		{
			name:     "empty",
			file:     "empty.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 0, Words: 0, Lines: 0},
		},
		{
			name:     "single char",
			file:     "single_char.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 1, Words: 0, Lines: 0},
		},
		{
			name:     "hello world",
			file:     "hello.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 12, Words: 2, Lines: 1},
		},
		{
			name:     "hello world with newline",
			file:     "hello_nl.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 12, Words: 2, Lines: 1},
		},
		{
			name:     "multiline",
			file:     "multiline.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 6, Words: 1, Lines: 2},
		},
		{
			name:     "unicode",
			file:     "unicode.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 5, Words: 1, Lines: 0},
		},
		{
			name:     "tabs",
			file:     "tabs.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 14, Words: 1, Lines: 1},
		},
		{
			name:     "only whitespace",
			file:     "only_ws.txt",
			flags:    Flags{CountBytes: true, CountWords: true, CountLines: true},
			expected: Result{Bytes: 6, Words: 3, Lines: 1},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := openTestdata(t, tt.file)
			
			context := &Context{
				File:     f,
				FilePath: f.Name(),
				Flags:    &tt.flags,
				Result:   &Result{},
			}
			
			Count(context)
			
			if context.Result.Lines != tt.expected.Lines {
				t.Errorf("Lines = %d, want %d", context.Result.Lines, tt.expected.Lines)
			}
			if context.Result.Words != tt.expected.Words {
				t.Errorf("Words = %d, want %d", context.Result.Words, tt.expected.Words)
			}
			if context.Result.Bytes != tt.expected.Bytes {
				t.Errorf("Bytes = %d, want %d", context.Result.Bytes, tt.expected.Bytes)
			}
		})
	}
}
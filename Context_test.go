package main

import (
	"testing"
)

func TestNewContext(t *testing.T) {
	ctx := NewContext("test.txt")
	
	if ctx.FilePath != "test.txt" {
		t.Errorf("FilePath = %q, want %q", ctx.FilePath, "test.txt")
	}
	
	if ctx.Flags == nil {
		t.Error("Flags should not be nil")
	}
	
	if ctx.Result == nil {
		t.Error("Result should not be nil")
	}
	
	if ctx.File != nil {
		t.Error("File should be nil initially")
	}
}
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
		errMsg  string
		check   func(*Context) error
	}{
		{
			name:    "no args",
			args:    []string{},
			wantErr: true,
			errMsg:  "usage: craft-wc [-clw] <file>",
		},
		{
			name:    "only file",
			args:    []string{"test.txt"},
			wantErr: false,
			check: func(ctx *Context) error {
				if ctx.FilePath != "test.txt" {
					return fmt.Errorf("FilePath = %q, want %q", ctx.FilePath, "test.txt")
				}
				if !ctx.Flags.CountBytes || !ctx.Flags.CountWords || !ctx.Flags.CountLines {
					return fmt.Errorf("expected all flags true, got %+v", ctx.Flags)
				}
				return nil
			},
		},
		{
			name:    "file with -c",
			args:    []string{"-c", "test.txt"},
			wantErr: false,
			check: func(ctx *Context) error {
				if ctx.FilePath != "test.txt" {
					return fmt.Errorf("FilePath = %q, want %q", ctx.FilePath, "test.txt")
				}
				if !ctx.Flags.CountBytes || ctx.Flags.CountWords || ctx.Flags.CountLines {
					return fmt.Errorf("expected only CountBytes true, got %+v", ctx.Flags)
				}
				return nil
			},
		},
		{
			name:    "file with -w -l",
			args:    []string{"-w", "-l", "test.txt"},
			wantErr: false,
			check: func(ctx *Context) error {
				if ctx.FilePath != "test.txt" {
					return fmt.Errorf("FilePath = %q, want %q", ctx.FilePath, "test.txt")
				}
				if ctx.Flags.CountBytes || !ctx.Flags.CountWords || !ctx.Flags.CountLines {
					return fmt.Errorf("expected CountWords and CountLines true, got %+v", ctx.Flags)
				}
				return nil
			},
		},
		{
			name:    "invalid flag",
			args:    []string{"-x", "test.txt"},
			wantErr: true,
			errMsg:  "invalid argument: -x",
		},
		{
			name:    "stdin mode",
			args:    []string{},
			wantErr: false,
			check: func(ctx *Context) error {
				if ctx.FilePath != "" {
					return fmt.Errorf("FilePath should be empty in stdin mode, got %q", ctx.FilePath)
				}
				if !ctx.Flags.CountBytes || !ctx.Flags.CountWords || !ctx.Flags.CountLines {
					return fmt.Errorf("expected all flags true, got %+v", ctx.Flags)
				}
				return nil
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate stdin if needed
			if tt.name == "stdin mode" {
				oldStdin := os.Stdin
				_, w, _ := os.Pipe()
				os.Stdin = w
				defer func() { os.Stdin = oldStdin }()
			}
			
			ctx, err := parseArgs(tt.args)
			
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if err.Error() != tt.errMsg {
					t.Errorf("error = %q, want %q", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if err := tt.check(ctx); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

func TestOpenFile(t *testing.T) {
	// Success path
	t.Run("success", func(t *testing.T) {
		ctx := NewContext("testdata/hello.txt")
		closeFunc, err := openFile(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer closeFunc()
		
		if ctx.File == nil {
			t.Error("File should be set")
		}
	})
	
	// Missing file path
	t.Run("missing file", func(t *testing.T) {
		ctx := NewContext("testdata/nonexistent.txt")
		_, err := openFile(ctx)
		if err == nil {
			t.Error("expected error for missing file")
		}
	})
	
	// Stdin mode
	t.Run("stdin", func(t *testing.T) {
		oldStdin := os.Stdin
		pr, pw, _ := os.Pipe()
		os.Stdin = pw
		defer func() { os.Stdin = oldStdin }()
		
		ctx := NewContext("")
		closeFunc, err := openFile(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer closeFunc()
		
		if ctx.File == nil {
			t.Error("File should be set")
		}
		
		// Write to stdin and verify
		pw.WriteString("hello world")
		pw.Close()
		
		buf := new(bytes.Buffer)
		io.Copy(buf, pr)
		if buf.String() != "hello world" {
			t.Errorf("stdin read failed: got %q, want %q", buf.String(), "hello world")
		}
	})
}
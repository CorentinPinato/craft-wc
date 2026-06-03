package main

import (
	"testing"
)

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantC    bool
		wantW    bool
		wantL    bool
		wantErr  bool
		errMsg   string
	}{
		{"no args", []string{}, true, true, true, false, ""},
		{"only -c", []string{"-c"}, true, false, false, false, ""},
		{"only -w", []string{"-w"}, false, true, false, false, ""},
		{"only -l", []string{"-l"}, false, false, true, false, ""},
		{"all flags", []string{"-c", "-w", "-l"}, true, true, true, false, ""},
		{"duplicate -c", []string{"-c", "-c"}, true, false, false, false, ""},
		{"invalid flag", []string{"-x"}, false, false, false, true, "invalid argument: -x"},
		{"known then invalid", []string{"-c", "-x"}, false, false, false, true, "invalid argument: -x"},
		{"invalid then known", []string{"-x", "-c"}, false, false, false, true, "invalid argument: -x"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := NewContext("test.txt")
			err := parseFlags(ctx, tt.args)
			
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
				if ctx.Flags.CountBytes != tt.wantC {
					t.Errorf("CountBytes = %v, want %v", ctx.Flags.CountBytes, tt.wantC)
				}
				if ctx.Flags.CountWords != tt.wantW {
					t.Errorf("CountWords = %v, want %v", ctx.Flags.CountWords, tt.wantW)
				}
				if ctx.Flags.CountLines != tt.wantL {
					t.Errorf("CountLines = %v, want %v", ctx.Flags.CountLines, tt.wantL)
				}
			}
		})
	}
}
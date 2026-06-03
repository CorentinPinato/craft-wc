package main

import "fmt"

type Result struct {
	Lines int
	Words int
	Bytes int
}

func formatResult(context *Context) string {
	line := ""
	if context.Flags.CountLines {
		line += fmt.Sprintf(" %d", context.Result.Lines)
	}
	if context.Flags.CountWords {
		line += fmt.Sprintf(" %d", context.Result.Words)
	}
	if context.Flags.CountBytes {
		line += fmt.Sprintf(" %d", context.Result.Bytes)
	}
	// If file path is empty
	// therefore we are in STDIN mode
	// and no file to display
	if context.FilePath != "" {
		line += fmt.Sprintf(" %s", context.FilePath)
	}

	return line
}

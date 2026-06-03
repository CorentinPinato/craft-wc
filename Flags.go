package main

import "fmt"

type Flags struct {
	CountBytes bool
	CountWords bool
	CountLines bool
}

func parseFlags(context *Context, args []string) error {
	for _, arg := range args {
		switch arg {
		case "-c":
			context.Flags.CountBytes = true
		case "-w":
			context.Flags.CountWords = true
		case "-l":
			context.Flags.CountLines = true
		default:
			return fmt.Errorf("invalid argument: %s", arg)
		}
	}

	if len(args) == 0 {
		context.Flags.CountBytes = true
		context.Flags.CountWords = true
		context.Flags.CountLines = true
	}
	
	return nil
}

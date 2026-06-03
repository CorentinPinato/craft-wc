package main

import (
	"fmt"
	"os"
)

func parseArgs(args []string) (*Context, error) {
	isStdin := isStdin()

	if !isStdin && len(args) < 1 {
		return nil, fmt.Errorf("usage: craft-wc [-clw] <file>")
	}

	lastIdx := len(args) - 1
	filePath := ""
	if !isStdin {
		filePath = args[lastIdx]
		args = args[:lastIdx]
	}
	context := NewContext(filePath)

	if err := parseFlags(context, args); err != nil {
		return nil, err
	}

	return context, nil
}

func openFile(context *Context) (func() error, error) {
	if isStdin() {
		context.File = os.Stdin
		return os.Stdin.Close, nil
	}

	file, err := os.Open(context.FilePath)
	if err != nil {
		return nil, err
	}
	context.File = file
	return file.Close, nil
}

func isStdin() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) == 0
}

func main() {
	context, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	closeFileFunc, err := openFile(context)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer closeFileFunc()

	Count(context)

	fmt.Println(formatResult(context))
}

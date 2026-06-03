package main

import (
	"bufio"
)

func Count(context *Context) {
	countBytes := 0
	countLines := 0
	countWords := 0

	scanner := bufio.NewScanner(context.File)
	scanner.Split(bufio.ScanBytes)

	for scanner.Scan() {
		b := scanner.Bytes()[0]

		countBytes += 1

		if b == byte(' ') && countBytes > 2 {
			countWords += 1
		}

		if b == byte('\n') && countBytes > 2 {
			countLines += 1
		}
	}
	if countBytes > 2 {
		countWords += 1
	}

	context.Result = &Result{
		Bytes: countBytes,
		Lines: countLines,
		Words: countWords,
	}
}

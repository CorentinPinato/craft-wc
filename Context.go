package main

import "os"

type Context struct {
	Flags    *Flags
	File     *os.File
	FilePath string
	Result   *Result
}

func NewContext(filePath string) *Context {
	return &Context{
		Flags:    &Flags{},
		File:     nil,
		FilePath: filePath,
		Result:   &Result{},
	}
}

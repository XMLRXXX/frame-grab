//go:build !windows

package main

func pickFile() string { return "" }

func pickFiles() []string { return nil }

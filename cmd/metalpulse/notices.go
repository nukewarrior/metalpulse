package main

import (
	"embed"
	"fmt"
)

//go:embed notices/*.txt
var notices embed.FS

func printNotices() error {
	files, err := notices.ReadDir("notices")
	if err != nil {
		return err
	}
	for _, file := range files {
		data, e := notices.ReadFile("notices/" + file.Name())
		if e != nil {
			return e
		}
		fmt.Printf("=== %s ===\n%s\n", file.Name(), data)
	}
	return nil
}

//go:build !cli

package main

import (
	"excelparser/gui"
	"log"
)

func main() {
	if err := gui.Run(); err != nil {
		log.Fatal(err)
	}
}

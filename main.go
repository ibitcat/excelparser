//go:build !cli

package main

import (
	_ "excelparser/assets"
	"log"
)

func main() {
	log.Println("initializing viva gui")
}

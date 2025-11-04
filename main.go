package main

import (
	"log"

	"otp/cmd"
)

func main() {
	if err := cmd.Start(); err != nil {
		log.Fatalf("application stopped with error: %v", err)
	}
}

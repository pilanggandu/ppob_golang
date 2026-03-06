package main

import (
	"log"

	"github.com/pilanggandu/ppob/internal/server"
)

func main() {
	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

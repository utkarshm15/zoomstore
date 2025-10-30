//go:build linux

package main

import (
	"log"

	"github.com/utkarshm15/zoomstore/internal/server"
)


func main() {
	log.Println("You can't lock up the darkness 🌑")
	err := server.RunAsyncServer()

	if err!=nil {
		log.Fatal(err)
	}
}


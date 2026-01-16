package main

import (
	"log"

	"github.com/webgoprojects/go-gin-template/routers"
)

func main() {
	// Setup router with all routes and middleware
	r := routers.SetupRouter()

	// Start the server
	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

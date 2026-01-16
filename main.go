package main

import (
	"github.com/gin-gonic/gin"
	"github.com/webgoprojects/go-gin-template/controllers"
	"github.com/webgoprojects/go-gin-template/middleware"
	"log"
)

func main() {
	r := gin.Default()

	// Set trusted proxies
	_ = r.SetTrustedProxies([]string{"192.168.0.1"})

	// Middleware
	r.Use(middleware.Logger())

	// Load HTML templates
	r.LoadHTMLGlob("templates/*")

	// Routes
	r.GET("/", controllers.Index)
	r.GET("/about", controllers.About)
	r.GET("/contact", controllers.Contact)
	r.POST("/contact", controllers.Contact)

	// Serve static files
	r.Static("/static", "./static")

	// Start the server
	log.Println("Starting server on :8080")
	r.Run(":8080")
}

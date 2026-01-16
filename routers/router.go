package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/webgoprojects/go-gin-template/controllers"
	"github.com/webgoprojects/go-gin-template/middleware"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Set trusted proxies
	_ = r.SetTrustedProxies([]string{"192.168.0.1"})

	// Middleware
	r.Use(middleware.Logger())

	// Load HTML templates
	r.LoadHTMLGlob("templates/*")

	// Serve static files
	r.Static("/static", "./static")

	// Define routes
	r.GET("/", controllers.Index)
	r.GET("/about", controllers.About)
	r.GET("/contact", controllers.Contact)

	return r
}

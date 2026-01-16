package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Contact(c *gin.Context) {
	if c.Request.Method == "GET" {
		c.HTML(http.StatusOK, "contact.html", gin.H{
			"Title": "Contact Us",
		})
		return
	}

	// Handle POST request
	var form struct {
		Name    string `form:"name" binding:"required"`
		Email   string `form:"email" binding:"required,email"`
		Message string `form:"message" binding:"required"`
	}

	if err := c.ShouldBind(&form); err != nil {
		c.HTML(http.StatusBadRequest, "contact.html", gin.H{
			"Title": "Contact Us",
			"Error": "Please fill in all fields correctly.",
		})
		return
	}

	// In a real application, you would save this to a database or send an email
	c.HTML(http.StatusOK, "contact.html", gin.H{
		"Title":   "Contact Us",
		"Success": "Thank you for your message! We'll get back to you soon.",
	})
}

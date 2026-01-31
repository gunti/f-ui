package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.GET("/api/rules", func(c *gin.Context) {
		type rule struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Enabled     bool   `json:"enabled"`
		}
		var rules = []rule{
			{"Test rule", "Provides access to the rules management system", true},
			{"Another rule", "Another description", false},
		}
		c.JSON(http.StatusOK, rules)
	})

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "main page",
		})
	})

	r.Run() // listen and serve on
}

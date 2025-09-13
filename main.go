package main

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	Message string `json:"message"`
}

func main() {

	r := gin.Default()


	r.GET("/", func(c *gin.Context) {
		c.JSON(200, Response{Message: "Hello World"})
	})

	
	r.Run(":8080")
}

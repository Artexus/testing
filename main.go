package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func Webhook(c *gin.Context) {
	log.Println(c.Request.Body)

	c.JSON(http, "OK")
}

func main() {
	r := gin.Default()

	r.POST("", Webhook)
	r.Run(":8080")
}

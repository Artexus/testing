package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func Webhook(c *gin.Context) {
	log.Println(c.Request.Body)

	c.JSON(200, "OK")
}

func main() {
	r := gin.Default()

	r.POST("", Webhook)
	r.Run(":8329")
}

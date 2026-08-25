package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Static("/assets", "./frontend/dist")
	router.StaticFS("/css", http.Dir("./frontend/dist/css"))
	router.StaticFS("/js", http.Dir("./frontend/dist/js"))
	router.StaticFS("/fonts", http.Dir("/frontend/dist/fonts"))

	router.LoadHTMLGlob("frontend/dist/index.html")

	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{})
	})

	//router.GET("/babylon-bee", func(c *gin.Context) {
	//	c.JSON(http.StatusOk, gin.H{})
	//})

	router.Run(":5000")
}

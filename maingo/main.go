package main

import "github.com/gin-gonic/gin"

var Secretkey = []byte("secretkey")

type User struct {
	Username string
}

var users = []User{}

type Credentials struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func main() {
	r := gin.Default()

	r.POST("/login", Login)

	r.POST("/signup", Signup)

	r.POST("/refresh", Refresh)

	r.GET("/profile", Profilemiddleware(), func(ctx *gin.Context) {
		ctx.String(200, "welcome user")
	})
	r.Run(":8081")
}

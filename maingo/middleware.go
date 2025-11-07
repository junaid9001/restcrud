package main

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Profilemiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken := c.GetHeader("Authorization")

		if accessToken == "" {
			c.String(400, "invalid credentails")
			c.Abort()
			return
		}

		accessToken = strings.TrimPrefix(accessToken, "Bearer ")

		tokenstring, err := jwt.Parse(accessToken, func(t *jwt.Token) (any, error) {
			return Secretkey, nil
		})

		if err != nil || !tokenstring.Valid {
			c.String(400, "invalid credentials")
			c.Abort()
			return
		}

		c.Next()

	}
}

package main

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

//signup

func Signup(c *gin.Context) {
	var cred Credentials

	if err := c.ShouldBindJSON(&cred); err != nil {
		c.String(401, "error whilebinding")
		return
	}

	for _, val := range users {
		if val.Username == cred.Username {
			c.String(401, "user already exist")
			return
		}
	}

	users = append(users, User{Username: cred.Username})

	c.JSON(200, gin.H{
		"status": cred.Username + " logeed succesfully",
	})

}

//login

func Login(c *gin.Context) {
	var cred Credentials

	if err := c.ShouldBindJSON(&cred); err != nil {
		c.String(401, "error whilebinding")
		return
	}

	var state bool

	for _, val := range users {
		if val.Username == cred.Username {
			state = true
		}
	}

	if !state {
		c.String(401, "please signup")
		return
	}

	accessToken, refreshToken := GenerateToken(cred.Username)

	c.JSON(200, gin.H{
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
	})

}

//refresh token

func Refresh(c *gin.Context) {

	refreshstring := c.GetHeader("Authorization")

	refreshstring = strings.TrimPrefix(refreshstring, "Bearer ")

	token, err := jwt.Parse(refreshstring, func(t *jwt.Token) (any, error) {
		return Secretkey, nil
	})

	if err != nil || !token.Valid {
		c.String(400, "error in refresh")
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.String(400, "error on refresh")
		return
	}

	username := claims["username"].(string)

	accesstoken, _ := GenerateToken(username)

	c.JSON(200, gin.H{
		"urnewaccesstoken": accesstoken,
	})
}

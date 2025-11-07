package main

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(name string) (accessToken, refreshToken string) {

	accessclaims := jwt.MapClaims{
		"username": name,
		"exp":      time.Now().Add(15 * time.Minute).Unix(),
	}

	accessjwt := jwt.NewWithClaims(jwt.SigningMethodHS256, accessclaims)

	accessToken, err := accessjwt.SignedString(Secretkey)

	if err != nil {
		return
	}

	refreshclaims := jwt.MapClaims{
		"username": name,
		"exp":      time.Now().Add(3600 * time.Minute).Unix(),
	}

	refreshjwt := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshclaims)
	refreshToken, err2 := refreshjwt.SignedString(Secretkey)
	if err2 != nil {
		return
	}

	return
}

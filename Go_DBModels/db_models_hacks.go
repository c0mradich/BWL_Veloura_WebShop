package db_models

import (
	_ "github.com/mattn/go-sqlite3"
    "time"
    "github.com/golang-jwt/jwt/v5"
    // "BWL_Veloura_Landing/JWT_utils"
)

func GenerateJWT(username string, key []byte) (string, error) {
    claims := jwt.MapClaims{
        "username": username,
        "exp":      time.Now().Add(time.Hour * 24).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(key)
}
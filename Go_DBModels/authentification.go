package db_models

import (
    "fmt"
    "net/http"

    "github.com/golang-jwt/jwt/v5"
    "BWL_Veloura_Landing/JWT_utils"
)

// middleware для авторизации
func Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        cookie, err := r.Cookie("token")
        if err != nil {
            http.Redirect(w, r, "/Login", http.StatusSeeOther)
            return
        }

        token, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("неожиданный метод подписи")
            }
            return JWT_utils.JwtKey, nil
        })

        if err != nil || !token.Valid {
            http.Redirect(w, r, "/users/Login", http.StatusSeeOther)
            return
        }

        next.ServeHTTP(w, r) // 👈 вот ключевое отличие
    })
}
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Хандлер для проверки пароля и авторизации.
func signinHandler(w http.ResponseWriter, r *http.Request) {
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "password not configured"})
		return
	}

	type userPass struct {
		Password string `json:"password"`
	}

	var userPassword userPass
	err := json.NewDecoder(r.Body).Decode(&userPassword)
	if err != nil {
		WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid json" + err.Error()})
		return
	}

	if pass == userPassword.Password {
		secret := []byte(pass)
		claims := jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signedToken, err := token.SignedString(secret)
		if err != nil {
			WriteJson(w, http.StatusInternalServerError, map[string]string{"error": "token err:" + err.Error()})
			return
		}

		WriteJson(w, http.StatusOK, map[string]string{"token": signedToken})
		return

	}

	WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "Неверный пароль"})

}

// мидлвейр для проверки авторизации пользователя по хранимому в куке токену
func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// смотрим наличие пароля
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			var token string // JWT-токен из куки
			// получаем куку
			cookie, err := r.Cookie("token")
			if err == nil {
				token = cookie.Value
			}
			valid := validToken(token, pass)

			if !valid {
				http.Error(w, "Authentification required", http.StatusUnauthorized)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// хелпер проверки токена
func validToken(tokenString, pass string) bool {
	if tokenString == "" {
		return false
	}
	parsed, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", t.Method.Alg())
		}
		return []byte(pass), nil
	})
	return err == nil && parsed.Valid
}

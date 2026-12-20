package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Секрет для подписи JWT. В учебном проекте можно оставить константой —
// важно, чтобы он был одинаковым при выдаче и проверке токена.
var jwtSecret = []byte("todo-scheduler-secret-key")

func passwordHash(pass string) string {
	h := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(h[:])
}

func makeToken(pass string) (string, error) {
	claims := jwt.MapClaims{
		"hash": passwordHash(pass),
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(jwtSecret)
}

func validateToken(tokenStr, pass string) bool {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return jwtSecret, nil
	})
	if err != nil || !t.Valid {
		return false
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	h, _ := claims["hash"].(string)
	// Сравниваем хэш из токена с хэшем текущего пароля:
	// если TODO_PASSWORD сменили — старый токен станет невалидным.
	return h == passwordHash(pass)
}

// auth — middleware: если TODO_PASSWORD не задан, пропускает всех;
// иначе требует валидный JWT в куке token, при ошибке — 401.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			next(w, r)
			return
		}
		cookie, err := r.Cookie("token")
		if err != nil || !validateToken(cookie.Value, pass) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

type signinInput struct {
	Password string `json:"password"`
}

func (a *API) signin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var in signinInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, "invalid json")
		return
	}
	expected := os.Getenv("TODO_PASSWORD")
	if expected == "" || in.Password != expected {
		writeError(w, "invalid password")
		return
	}
	token, err := makeToken(in.Password)
	if err != nil {
		writeError(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

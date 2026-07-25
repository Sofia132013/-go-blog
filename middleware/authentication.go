package authentication

import (
	"net/http"
	"strings"

	"go-blog/handler"
)

func Auth(f http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
    email, exists := handler.GetEmailFromToken(token)

	if !exists {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	r.Header.Set("X-User-Email", email)
	f(w, r)
	})
}


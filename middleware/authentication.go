package authentication

import ("net/http")

func Auth(f http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	token := r.Header.Get("Authorization")
	if token != "Bearer secrettoken" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	f(w, r)
	})
}
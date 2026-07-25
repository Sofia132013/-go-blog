package main

import (
	"log"
	"net/http"

	"go-blog/router"
)

/*
Function main - a entry point to programm
Execution of the program starts from here
*/

func main() {
	mux := router.NewRouter()

	log.Println("Server is running on http://localhost:3030")

	err := http.ListenAndServe(":3030", enableCORS(mux))
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}

// function for enabling CORS to allows a frontend from another origin to send requests to this API
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// allow requests from any origin
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// 	tell the browser which HTTP methods are allowed
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// tell the browser which request headers are allowed
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// every request first passes through CORS middleware and then goes to the router
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

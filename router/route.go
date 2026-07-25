package router

import (
	"net/http"

	"go-blog/handler"
	middleware "go-blog/middleware"
)

func NewRouter() *http.ServeMux {
	// create a new server mux to handle http requests
	mux := http.NewServeMux()

	// register the handler functions for each route
	mux.HandleFunc("POST /register", handler.RegisterUser)
	mux.HandleFunc("POST /login", handler.LoginUser)
	mux.HandleFunc("POST /posts", middleware.Auth(handler.CreatePost))
	mux.HandleFunc("GET /posts", handler.GetPosts)
	mux.HandleFunc("GET /posts/autocomplete", handler.AutocompleteHandler)
	mux.HandleFunc("GET /posts/{slug}", middleware.Auth(handler.GetPostBySlug))
	mux.HandleFunc("PUT /posts/{slug}", middleware.Auth(handler.UpdatePost))
	mux.HandleFunc("DELETE /posts/{slug}", middleware.Auth(handler.DeletePost))

	// return the mux to be used in the main function
	return mux
}

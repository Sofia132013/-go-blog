package router

import (
	"net/http"
	"go-blog/handler"
)

func NewRouter() *http.ServeMux {
	// create a new server mux to handle http requests
	mux := http.NewServeMux()

	// register the handler functions for each route
	mux.HandleFunc("POST /posts", handler.CreatePost)
	mux.HandleFunc("GET /posts", handler.GetPosts)
	mux.HandleFunc("GET /posts/{slug}", handler.GetPostBySlug)
	mux.HandleFunc("PUT /posts/{slug}", handler.UpdatePost)
	mux.HandleFunc("DELETE /posts/{slug}", handler.DeletePost)

	// return the mux to be used in the main function
	return mux
}
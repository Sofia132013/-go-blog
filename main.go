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

	err := http.ListenAndServe(":3030", mux)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}

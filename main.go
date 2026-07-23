package main 

/*
import libraries 
fmt: for formatted I/O
io/ioutil: for reading files
log: for logging
net/http: for HTTP client and server implementations
os: for OS functionality
*/

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)
/*
Function main - a entry point to programm
Execution of the program starts from here
*/

/*
func handler(w http.ResponseWriter, r *http.Request){
	slug := r.PathValue("slug")
	fmt.Fprintln(w, "Post:", slug)
}*/

func main() {
	/*http multiplexer for handling different HTTP routes */
	mux := http.NewServeMux()

	/*when get Post request, call postHandler function */
	mux.HandleFunc("GET /posts/{slug}", postHandler(&FileReader{}))

	fmt.Println("Server is running on http://localhost:3030")
	
	err := http.ListenAndServe(":3030", mux)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
}
/*defines the contract for reading content by slug */
type SlugReader interface {
	Read(slug string) (string, error)
}

/*interface for reading from files */
type FileReader struct {}


/* function for reading from files */
func (fr *FileReader) Read(slug string) (string, error) {
	// Implement file reading logic 
	f, err := os.Open(slug + ".txt")
	if err != nil {
		return "", err
	}
	defer f.Close()

	b, err := ioutil.ReadAll(f)
	if err != nil {
		return "", err
	}

	return string(b), nil
	
}
/*function for handling post requests */
func postHandler(sl SlugReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		postFile, err := sl.Read(slug)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		fmt.Fprintln(w, postFile)
	}

}
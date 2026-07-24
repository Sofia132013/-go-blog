package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"

	"go-blog/model"
)


var allPosts = make(map[string]model.Post)

// mutex protects the map from simultaneous access
var postsMutex sync.RWMutex 

// sends any value as a json response
func writeJSONResponse(w http.ResponseWriter, statusCode int, data any) {
	// just send information about content type of response
	w.Header().Set("Content-Type", "application/json")
	// send http status code before writing response body
	w.WriteHeader(statusCode)
	// convert to json and write it to response
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("Error encoding JSON response:", err)
	}
}


func CreatePost(w http.ResponseWriter, r *http.Request) {

	var post model.Post

	// create a decoder that can read jsonfrom the request body
	decoder := json.NewDecoder(r.Body)
	// check for unknown fields in the json and return an error if any are found
	decoder.DisallowUnknownFields()

	// read json body and save it to the post or return error
	err := decoder.Decode(&post) 
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	
	// remove unnecessary spaces from the fields 
	post.Slug = strings.TrimSpace(post.Slug)
	post.Title = strings.TrimSpace(post.Title)
	post.Content = strings.TrimSpace(post.Content)
	post.Author = strings.TrimSpace(post.Author)

	// validate required fields
	if post.Slug == "" || post.Title == "" || post.Content == "" || post.Author == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// lock the map because going to change it and don't want someone to read or write to it at the same time
	postsMutex.Lock()

	// check uniqueness of the slug and return error if it already exists
	if _, exists := allPosts[post.Slug]; exists {
		// unlock the map before leaving the function
		postsMutex.Unlock()
		http.Error(w, "Post with the same slug already exists", http.StatusConflict)
		return
	}

	allPosts[post.Slug] = post
	postsMutex.Unlock()

	// return created post with status code 201 (Created)
	writeJSONResponse(w, http.StatusCreated, post)
}


func GetPosts(w http.ResponseWriter, r *http.Request) {
	// lock the map for reading while copy its posts 
	postsMutex.RLock()
	
	// сreate an empty list and reserve space for all posts
	posts := make([]model.Post, 0, len(allPosts))

	// copy every post from the map into the slice
	for _, post := range allPosts {
		posts = append(posts, post)
	}
	
	// unlock the map after reading
	postsMutex.RUnlock()
 
	// sort the posts by title in ascending order to make it easier to read and find specific posts
	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Title < posts[j].Title
	})

	writeJSONResponse(w, http.StatusOK, posts)
}

func GetPostBySlug(w http.ResponseWriter, r *http.Request) {

	// get the slug from the request path
	slug := r.PathValue("slug")
    
	// use a read lock because i only need to read from the map and want have relaible data while reading
	postsMutex.RLock()
	post, exists := allPosts[slug]
	// unlock the map after reading
	postsMutex.RUnlock()
	
	if !exists {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	writeJSONResponse(w, http.StatusOK, post)
}


func UpdatePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var updatedPost model.Post

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&updatedPost); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	updatedPost.Slug = strings.TrimSpace(updatedPost.Slug)
	updatedPost.Title = strings.TrimSpace(updatedPost.Title)
	updatedPost.Content = strings.TrimSpace(updatedPost.Content)
	updatedPost.Author = strings.TrimSpace(updatedPost.Author)

	if updatedPost.Title == "" || updatedPost.Content == "" || updatedPost.Author == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}
	// lock the map because i going to replace a value.
	postsMutex.Lock()
	
	if _, exists := allPosts[slug]; !exists {
		postsMutex.Unlock()
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	allPosts[slug] = updatedPost
	postsMutex.Unlock()

	writeJSONResponse(w, http.StatusOK, updatedPost)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	// lock the map because i going to delete a value
	postsMutex.Lock()
	
	if _, exists := allPosts[slug]; !exists {
		postsMutex.Unlock()
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	delete(allPosts, slug)
	postsMutex.Unlock()

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Post deleted successfully"})
}

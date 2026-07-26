package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
	"go-blog/model"
)


var allPosts = make(map[string]model.Post)
var usersByEmail = make(map[string]model.User)
var sessionsByToken = make(map[string]string)

// mutex protects the map from simultaneous access
var postsMutex sync.RWMutex 
var usersMutex sync.RWMutex
var sessionsMutex sync.RWMutex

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

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	var user model.User
	
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&user); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	user.Username = strings.TrimSpace(user.Username)
	user.Email = strings.TrimSpace(user.Email)
	user.Password = strings.TrimSpace(user.Password)

	if user.Username == "" || user.Email == "" || user.Password == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	usersMutex.Lock()
	defer usersMutex.Unlock()
	
	if _, exists := usersByEmail[user.Email]; exists {
		http.Error(w, "User with this email already exists", http.StatusConflict)
		return
	}

	usersByEmail[user.Email] = user
	writeJSONResponse(w, http.StatusCreated, user)
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var loginData model.User
	
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&loginData); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	usersMutex.RLock()
	user, exists := usersByEmail[loginData.Email]
	usersMutex.RUnlock()

	if !exists || user.Password != loginData.Password {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	token := "token-" + user.Email

	sessionsMutex.Lock()
	sessionsByToken[token] = user.Email
	sessionsMutex.Unlock()

	writeJSONResponse(w, http.StatusOK, map[string]string{
		"message": "Login successful",
		"token":   token,
		"username": user.Username,
		"email": user.Email,
	})
}

func GetEmailFromToken(token string) (string, bool) {
	sessionsMutex.RLock()
	email, exists := sessionsByToken[token]
	sessionsMutex.RUnlock()

	return email, exists

}

func CreatePost(w http.ResponseWriter, r *http.Request) {

	var post model.Post

	// create a decoder that can read jsonfrom the request body
	decoder := json.NewDecoder(r.Body)
	// check for unknown fields in the json and return an error if any are found
	decoder.DisallowUnknownFields()

	currentUserEmail := r.Header.Get("X-User-Email")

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
	post.Author = currentUserEmail
	post.CreatedAt = time.Now().Format("2006-01-02 15:04")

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
		suggestions := findSimilarSlugs(slug)
		response := model.NotFoundSlug{
			Error:       "Post not found",
			Suggestions: suggestions,
		}
		writeJSONResponse(w, http.StatusNotFound, response)
		return
	}
	
	writeJSONResponse(w, http.StatusOK, post)
}


func UpdatePost(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(r.PathValue("slug"))

	var updatedPost model.UpdatePostRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&updatedPost); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	updatedPost.Title = strings.TrimSpace(updatedPost.Title)
	updatedPost.Content = strings.TrimSpace(updatedPost.Content)
	updatedPost.Author = strings.TrimSpace(updatedPost.Author)

	if updatedPost.Title == "" || updatedPost.Content == "" || updatedPost.Author == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}
	// lock the map because i going to replace a value.
	postsMutex.Lock()

	currentPost, exists := allPosts[slug]
	
	if !exists {
		postsMutex.Unlock()
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	currentUserEmail := r.Header.Get("X-User-Email")
	if currentPost.Author != currentUserEmail {
	postsMutex.Unlock()
	http.Error(w, "Forbidden", http.StatusForbidden)
	return
}

	currentPost.Title = updatedPost.Title
	currentPost.Content = updatedPost.Content
	currentPost.Tags = updatedPost.Tags

	allPosts[slug] = currentPost
	postsMutex.Unlock()

	writeJSONResponse(w, http.StatusOK, currentPost)
}

func DeletePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	// lock the map because i going to delete a value
	postsMutex.Lock()
	currentPost, exists := allPosts[slug]
	if !exists {
		postsMutex.Unlock()
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	currentUserEmail := r.Header.Get("X-User-Email")
	if currentPost.Author != currentUserEmail {
		postsMutex.Unlock()
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	

	delete(allPosts, slug)
	postsMutex.Unlock()

	writeJSONResponse(w, http.StatusOK, map[string]string{"message": "Post deleted successfully"})
}

func levenshteinDistance(s1, s2 string) int {
	
	// convert strings to  runse to work with unicode characters 
	r1 := []rune(s1)
	r2 := []rune(s2)

	// add 1 extra row and column for the empty string case
	rows := len(r1) + 1
	cols := len(r2) + 1


	// table for storing the distances between prefixes of the two strings
	table := make([][]int, rows)
	for i := range table {
		table[i] = make([]int, cols)
	}

	// initialize the first row and column of the table
	for i := 0; i < rows; i++ {
		table[i][0] = i
	}
	for j := 0; j < cols; j++ {
		table[0][j] = j
	}


	// calculate the distances for each pair of prefixes of the two strings
	for i := 1; i < rows; i++ {
		for j := 1; j < cols; j++ {
			cost := 0

			// if the characters are different, the cost is 1, otherwise it's 0
			if r1[i-1] != r2[j-1] {
				cost = 1
			}

			// cost of deleting 1 character from s1
			delete := table[i-1][j] + 1

			// cost of inserting 1 character into s1
			insert := table[i][j-1] + 1

			// cost of replacing 1 character in s1 with a character from s2
			replace := table[i-1][j-1] + cost

			table[i][j] = min(delete, insert, replace)
		}
	}
	
	return table[rows-1][cols-1]

}

/* Example of the Levenshtein distance table for the strings "cat" and "cut":
       ""  c  cu  cut
""      0  1   2   3
c       1  0   1   2
ca      2  1   1   2
cat     3  2   2   1
*/

func min(a, b, c int) int {

	smallest := a
	if b < smallest {
		smallest = b
	}
	if c < smallest {
		smallest = c
	}
	return smallest
}


func findSimilarSlugs(slug string) []string {
	suggestedSlugs := []string{}

  	postsMutex.RLock()

	for existingSlug := range allPosts {
		distance := levenshteinDistance(slug, existingSlug)
		if distance <= 2 {
			suggestedSlugs = append(suggestedSlugs, existingSlug)
		}
	}

	postsMutex.RUnlock()
	return suggestedSlugs
}


// creates new one empty node of the Trie

func NewTrieNode() *model.TrieNode {
	return &model.TrieNode{
		// create an empty map to add child nodes
		Children: make(map[rune]*model.TrieNode),
	}
}

// adds one complete slug to the Trie

func insertSlug(root *model.TrieNode, slug string) {

	current := root

	// go through the slug one character at a time
	for _, char := range slug {

		// check if a child node for this character already exists
		if current.Children[char] == nil {

			// if node dosen't exist, create a new empty node fo it 
			current.Children[char] = NewTrieNode()
		}

		// move to the child node for this character
		current = current.Children[char]
	}

	current.IsEnd = true
	current.Slug = slug
}

// finds every complete slug below the given Trie node
func collectSlugs(node *model.TrieNode) []string {

	// contain all slugs found below the current node
	results := []string{}

	// complete slug finishes at the current node
	if node.IsEnd {
		results = append(results, node.Slug)
	}
	
	// visit every child node
	for _, child := range node.Children {
		
		// collect all complete slugs stored below this child node
		childResults := collectSlugs(child)

		// every slug from childResults to the main results slice
		results = append(results, childResults...)
	}

	return results

}

// returns all existing post slugs that start with the given prefix
func autocomplete(prefix string) []string {

	root := NewTrieNode()
	postsMutex.RLock()

	// add every existing slug to the Trie

	for slug := range allPosts {
		insertSlug(root, slug)
	}

	postsMutex.RUnlock()

	current := root

	for _, char := range prefix {

		// try to find the child node for the current prefix character
		next := current.Children[char]

		// return empty list because there are no child node for this character
		if next == nil {
			return []string{}
		}

		// move to the next node and continue with the next prefix character
		current = next
	}

	//final character of the prefix
	results := collectSlugs(current)

	return results
}


func AutocompleteHandler(w http.ResponseWriter, r *http.Request) {

	// read prefix query parameter from (Ep: /posts/autocomplete?prefix=go)
	// the value will be "go"
	prefix := strings.TrimSpace(r.URL.Query().Get("prefix"))

	if prefix == "" {
		http.Error(w, "Missing prefix parameter", http.StatusBadRequest)
		return
	}

	// find all existing slugs that start with prefix
	suggestions := autocomplete(prefix)
	writeJSONResponse(w, http.StatusOK, suggestions)
}


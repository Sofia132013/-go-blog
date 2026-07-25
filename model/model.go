package model

type Post struct {
	Slug      string   `json:"slug"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
	Tags      []string `json:"tags"`
	Author    string   `json:"author"`
	CreatedAt string   `json:"createdAt"`
}

type UpdatePostRequest struct {
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
	Author  string   `json:"author"`
}

type User struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type NotFoundSlug struct {
	Error       string   `json:"error"`
	Suggestions []string `json:"suggestions"`
}

type TrieNode struct {
	Children map[rune]*TrieNode // map of child nodes for each character
	IsEnd    bool
	Slug     string
}


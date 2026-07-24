# Go Blog Prototype

This is a simple blog system prototype written in Go.

The current version works as a JSON API. A user can create, read, update, and delete blog posts. Posts are stored in memory while the server is running.

## Implemented

- Go HTTP server using the standard `net/http` package.
- Routes for working with blog posts:

```text
POST /posts
GET /posts
GET /posts/{slug}
PUT /posts/{slug}
DELETE /posts/{slug}
```

## How It Works

The server stores posts in a map where the post slug is used as a key.

For example, if a post has this slug:

```text
first-post
```

then it can be opened with this URL:

```text
http://localhost:3030/posts/first-post
```

If the post exists, the server returns it as JSON. If the post does not exist, the server returns:

```text
Post not found
```

## How to Run

Open the terminal in the project folder:

```bash
cd /home/sofi/Blog/go-blog
```

Run the server:

```bash
go run main.go
```

## How to Test

Create a new post:

```bash
curl -X POST http://localhost:3030/posts \
  -H "Content-Type: application/json" \
  -d '{
    "slug": "first-post",
    "title": "My First Post",
    "content": "Hello from my Abboba blog!",
    "tags": ["go", "blog"],
    "author": "Abboba"
  }'
```

Get all posts:

```bash
curl http://localhost:3030/posts
```

Get one post by slug:

```bash
curl http://localhost:3030/posts/first-post
```

Update the post:

```bash
curl -X PUT http://localhost:3030/posts/first-post \
  -H "Content-Type: application/json" \
  -d '{
    "slug": "first-post",
    "title": "Updated Post",
    "content": "This post was updated by Abboba",
    "tags": ["go"],
    "author": "Abboba"
  }'
```

Delete the post:

```bash
curl -X DELETE http://localhost:3030/posts/first-post
```

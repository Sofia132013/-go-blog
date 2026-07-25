# Go Blog Prototype

This is a simple blog system prototype written in Go.

The current version works as a JSON API with a React frontend. A user can register, log in, create, read, update, and delete blog posts. Posts and users are stored in memory while the server is running.

## Implemented

- Go HTTP server using the standard `net/http` package.
- React frontend for viewing, creating, updating, and searching posts.
- Routes for working with users and blog posts:

```text
POST /register
POST /login
POST /posts
GET /posts
GET /posts/{slug}
PUT /posts/{slug}
DELETE /posts/{slug}
```

- "Did you mean?" suggestions for missing slugs using Levenshtein distance.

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

If the post exists, the server returns it as JSON. If the post does not exist, the server returns an error with similar slug suggestions.

Authorization currently works only partially. All users use the same token, so any authorized user can edit any post. This will be fixed later.

## How to Run

Open the terminal in the backend project folder:

```bash
cd /home/sofi/Blog/go-blog
```

Run the backend server:

```bash
go run main.go
```

Open another terminal in the frontend folder:

```bash
cd /home/sofi/Blog/go-blog/front
```

Run the frontend:

```bash
npm run dev
```

## How to Test in Terminal

Register a user:

```bash
curl -X POST http://localhost:3030/register \
  -H "Content-Type: application/json" \
  -d '{"username":"Sofi","email":"sofi@example.com","password":"123456"}'
```

Log in:

```bash
curl -X POST http://localhost:3030/login \
  -H "Content-Type: application/json" \
  -d '{"username":"Sofi","email":"sofi@example.com","password":"123456"}'
```

Create a new post:

```bash
curl -X POST http://localhost:3030/posts \
  -H "Content-Type: application/json" \
  -d '{
    "slug": "first-post",
    "title": "My First Post",
    "content": "Hello from my Go blog!",
    "tags": ["Technology"],
    "author": "Sofi"
  }'
```

Get all posts:

```bash
curl http://localhost:3030/posts
```

Get one post by slug:

```bash
curl http://localhost:3030/posts/first-post \
  -H "Authorization: Bearer secrettoken"
```

Test "Did you mean?" suggestions:

```bash
curl http://localhost:3030/posts/frst-post \
  -H "Authorization: Bearer secrettoken"
```

Update the post:

```bash
curl -X PUT http://localhost:3030/posts/first-post \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer secrettoken" \
  -d '{
    "title": "Updated Post",
    "content": "This post was updated.",
    "tags": ["Technology"],
    "author": "Sofi"
  }'
```

Delete the post:

```bash
curl -X DELETE http://localhost:3030/posts/first-post \
  -H "Authorization: Bearer secrettoken"
```

## How to Test on the Website

Start the backend and frontend.

Open the frontend URL shown by Vite in the terminal.

Register in with:

```text
abboba / abboba@example.com / 123456
```

Create a new post with the `+ Write` button.

Use the slug search field to search for an existing slug, for example:

```text
first-post
```

Search for a similar but incorrect slug to test suggestions:

```text
frst-post
```

Use the `Edit` button to update a post.

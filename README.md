# Go Blog Prototype

This is a simple blog system prototype written in Go.

The current version: user opens a post URL, the server finds the matching text file, reads it, and displays its content.

## Implemented

- Go HTTP server using the standard `net/http` package.
- Route for reading blog posts:

## How It Works

When the user opens this URL:

```text
http://localhost:3030/posts/how-find-abboba
```

the server takes the slug:

```text
how-find-abboba
```

Then it searches for this file in the project folder:

```text
how-find-abboba.txt
```

If the file exists, the server displays its text. If the file does not exist, the server returns:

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

Make sure the text file exists inside the `go-blog` folder:

```text
how-find-abboba.txt
```

Then open this URL in the browser:

```text
http://localhost:3030/posts/how-find-abboba
```


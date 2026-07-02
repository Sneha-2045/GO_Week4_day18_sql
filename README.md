# Day 18 - Blog Creation API (Go + Gin + PostgreSQL)

##  Overview

This project demonstrates a simple **Blog Creation REST API** built using **Go (Golang)**, **Gin**, **GORM**, and **PostgreSQL**. The API accepts blog details in JSON format, validates the request, stores the data in the database, and returns the created blog as a JSON response.

---

## Tech Stack

- Go (Golang)
- Gin Web Framework
- GORM
- PostgreSQL
- REST API
- JSON

---

## 📂 Project Structure

```
GO_day18/
│── config/
│   └── db.go
│── controllers/
│   └── blogController.go
│── models/
│   └── blog.go
│── routes/
│   └── routes.go
│── main.go
│── go.mod
│── go.sum
└── README.md
```

---

##  Features

- PostgreSQL database connection
- Auto migration using GORM
- Blog model creation
- Create Blog REST API
- JSON request validation
- Automatic timestamps
- Clean folder structure

---

##  API Endpoint

### Create Blog

**POST**

```
http://localhost:8080/blogs
```

### Request Body

```json
{
    "title": "My First Blog",
    "content": "Learning Go with Gin Framework",
    "author": "Sneha Gupta"
}
```

### Success Response

```json
{
    "message": "Blog Created Successfully",
    "blog": {
        "id": 1,
        "title": "My First Blog",
        "content": "Learning Go with Gin Framework",
        "author": "Sneha Gupta",
        "created_at": "2026-07-03T02:45:00Z",
        "updated_at": "2026-07-03T02:45:00Z"
    }
}
```

---

## 🗄️ Database Table

```sql
CREATE TABLE blogs (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    author VARCHAR(255) NOT NULL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

---

##  How to Run

### 1. Clone the repository

```bash
git clone <repository-url>
cd GO_day18
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Configure PostgreSQL

Update the database connection in `config/db.go`.

Example:

```go
dsn := "host=localhost user=snehamittal dbname=blogdb port=5432 sslmode=disable"
```

### 4. Run the project

```bash
go run .
```

Server starts on:

```
http://localhost:8080
```

---

## 🧪 Testing

Using Postman:

- **Method:** POST
- **URL:** `http://localhost:8080/blogs`

Headers:

```
Content-Type: application/json
```

Body:

```json
{
    "title": "Go with Gin",
    "content": "Building REST APIs using Gin and PostgreSQL.",
    "author": "Sneha Gupta"
}
```

---

##  What I Learned

- Connecting Go with PostgreSQL using GORM
- Auto migration of database tables
- Building REST APIs with Gin
- Handling JSON requests and responses
- Creating structured Go applications
- Performing database operations using GORM

---



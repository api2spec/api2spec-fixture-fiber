package main

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type HealthStatus struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Post struct {
	ID     int    `json:"id"`
	UserID int    `json:"userId"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func main() {
	app := fiber.New()
	app.Use(logger.New())

	// Health routes
	app.Get("/health", health)
	app.Get("/health/ready", ready)

	// User routes
	users := app.Group("/users")
	users.Get("/", listUsers)
	users.Post("/", createUser)
	users.Get("/:id", getUser)
	users.Put("/:id", updateUser)
	users.Delete("/:id", deleteUser)
	users.Get("/:id/posts", getUserPosts)

	// Post routes
	posts := app.Group("/posts")
	posts.Get("/", listPosts)
	posts.Post("/", createPost)
	posts.Get("/:id", getPost)

	app.Listen(":8080")
}

func health(c *fiber.Ctx) error {
	return c.JSON(HealthStatus{Status: "ok", Version: "0.1.0"})
}

func ready(c *fiber.Ctx) error {
	return c.JSON(HealthStatus{Status: "ready", Version: "0.1.0"})
}

func listUsers(c *fiber.Ctx) error {
	users := []User{
		{ID: 1, Name: "Alice", Email: "alice@example.com"},
		{ID: 2, Name: "Bob", Email: "bob@example.com"},
	}
	return c.JSON(users)
}

func getUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	return c.JSON(User{ID: id, Name: "Sample User", Email: "user@example.com"})
}

func createUser(c *fiber.Ctx) error {
	var user User
	c.BodyParser(&user)
	user.ID = 1
	return c.Status(fiber.StatusCreated).JSON(user)
}

func updateUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var user User
	c.BodyParser(&user)
	user.ID = id
	return c.JSON(user)
}

func deleteUser(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

func getUserPosts(c *fiber.Ctx) error {
	userID, _ := strconv.Atoi(c.Params("id"))
	posts := []Post{{ID: 1, UserID: userID, Title: "User Post", Body: "Content"}}
	return c.JSON(posts)
}

func listPosts(c *fiber.Ctx) error {
	posts := []Post{
		{ID: 1, UserID: 1, Title: "First Post", Body: "Hello world"},
		{ID: 2, UserID: 1, Title: "Second Post", Body: "Another post"},
	}
	return c.JSON(posts)
}

func getPost(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	return c.JSON(Post{ID: id, UserID: 1, Title: "Sample Post", Body: "Post body"})
}

func createPost(c *fiber.Ctx) error {
	var post Post
	c.BodyParser(&post)
	post.ID = 1
	return c.Status(fiber.StatusCreated).JSON(post)
}

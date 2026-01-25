// SPDX-FileCopyrightText: 2026 api2spec
// SPDX-License-Identifier: FSL-1.1-MIT

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupApp creates a Fiber app configured for testing (without logger middleware).
func setupApp() *fiber.App {
	app := fiber.New()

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

	return app
}

// =============================================================================
// Health Endpoint Tests
// =============================================================================

func TestHealth_ReturnsOKStatus(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result HealthStatus
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, "ok", result.Status)
	assert.Equal(t, "0.1.0", result.Version)
}

func TestHealthReady_ReturnsReadyStatus(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result HealthStatus
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	assert.Equal(t, "ready", result.Status)
	assert.Equal(t, "0.1.0", result.Version)
}

// =============================================================================
// User Endpoint Tests
// =============================================================================

func TestListUsers_ReturnsUserList(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodGet, "/users/", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var users []User
	err = json.NewDecoder(resp.Body).Decode(&users)
	require.NoError(t, err)

	assert.Len(t, users, 2)
	names := []string{users[0].Name, users[1].Name}
	assert.Contains(t, names, "Alice")
	assert.Contains(t, names, "Bob")
}

func TestGetUser_ReturnsUser(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		expectedID     int
		expectedStatus int
	}{
		{
			name:           "valid user ID",
			userID:         "1",
			expectedID:     1,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "another valid user ID",
			userID:         "42",
			expectedID:     42,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "zero user ID",
			userID:         "0",
			expectedID:     0,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var user User
			err = json.NewDecoder(resp.Body).Decode(&user)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedID, user.ID)
			assert.Equal(t, "Sample User", user.Name)
			assert.Equal(t, "user@example.com", user.Email)
		})
	}
}

func TestCreateUser_ReturnsCreatedUser(t *testing.T) {
	tests := []struct {
		name           string
		body           User
		expectedStatus int
	}{
		{
			name: "valid user creation",
			body: User{
				Name:  "New User",
				Email: "newuser@example.com",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "user with only name",
			body: User{
				Name: "Name Only",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "empty user",
			body:           User{},
			expectedStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			body, err := json.Marshal(tt.body)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/users/", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var user User
			err = json.NewDecoder(resp.Body).Decode(&user)
			require.NoError(t, err)

			assert.Equal(t, 1, user.ID)
			assert.Equal(t, tt.body.Name, user.Name)
			assert.Equal(t, tt.body.Email, user.Email)
		})
	}
}

func TestCreateUser_InvalidJSON_AcceptsAnyBody(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodPost, "/users/", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// The current implementation doesn't validate the body,
	// so it returns 201 even with invalid JSON (body parser silently fails).
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestUpdateUser_ReturnsUpdatedUser(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		body           User
		expectedStatus int
		expectedID     int
	}{
		{
			name:   "valid update",
			userID: "1",
			body: User{
				Name:  "Updated Name",
				Email: "updated@example.com",
			},
			expectedStatus: http.StatusOK,
			expectedID:     1,
		},
		{
			name:   "update different user",
			userID: "99",
			body: User{
				Name:  "Another Update",
				Email: "another@example.com",
			},
			expectedStatus: http.StatusOK,
			expectedID:     99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			body, err := json.Marshal(tt.body)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPut, "/users/"+tt.userID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var user User
			err = json.NewDecoder(resp.Body).Decode(&user)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedID, user.ID)
			assert.Equal(t, tt.body.Name, user.Name)
			assert.Equal(t, tt.body.Email, user.Email)
		})
	}
}

func TestDeleteUser_ReturnsNoContent(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		expectedStatus int
	}{
		{
			name:           "delete existing user",
			userID:         "1",
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "delete another user",
			userID:         "999",
			expectedStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodDelete, "/users/"+tt.userID, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			body, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			assert.Empty(t, body)
		})
	}
}

func TestGetUserPosts_ReturnsUserPosts(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		expectedUserID int
		expectedStatus int
	}{
		{
			name:           "get posts for user 1",
			userID:         "1",
			expectedUserID: 1,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "get posts for user 42",
			userID:         "42",
			expectedUserID: 42,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID+"/posts", nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var posts []Post
			err = json.NewDecoder(resp.Body).Decode(&posts)
			require.NoError(t, err)

			assert.Len(t, posts, 1)
			assert.Equal(t, tt.expectedUserID, posts[0].UserID)
			assert.Equal(t, "User Post", posts[0].Title)
		})
	}
}

// =============================================================================
// Post Endpoint Tests
// =============================================================================

func TestListPosts_ReturnsPostList(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodGet, "/posts/", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var posts []Post
	err = json.NewDecoder(resp.Body).Decode(&posts)
	require.NoError(t, err)

	assert.Len(t, posts, 2)
	titles := []string{posts[0].Title, posts[1].Title}
	assert.Contains(t, titles, "First Post")
	assert.Contains(t, titles, "Second Post")
}

func TestGetPost_ReturnsPost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		expectedID     int
		expectedStatus int
	}{
		{
			name:           "valid post ID",
			postID:         "1",
			expectedID:     1,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "another valid post ID",
			postID:         "100",
			expectedID:     100,
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodGet, "/posts/"+tt.postID, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var post Post
			err = json.NewDecoder(resp.Body).Decode(&post)
			require.NoError(t, err)

			assert.Equal(t, tt.expectedID, post.ID)
			assert.Equal(t, "Sample Post", post.Title)
			assert.Equal(t, "Post body", post.Body)
		})
	}
}

func TestCreatePost_ReturnsCreatedPost(t *testing.T) {
	tests := []struct {
		name           string
		body           Post
		expectedStatus int
	}{
		{
			name: "valid post creation",
			body: Post{
				UserID: 1,
				Title:  "New Post",
				Body:   "Post content",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "post with minimal data",
			body: Post{
				Title: "Minimal Post",
			},
			expectedStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			body, err := json.Marshal(tt.body)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/posts/", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			var post Post
			err = json.NewDecoder(resp.Body).Decode(&post)
			require.NoError(t, err)

			assert.Equal(t, 1, post.ID)
			assert.Equal(t, tt.body.UserID, post.UserID)
			assert.Equal(t, tt.body.Title, post.Title)
			assert.Equal(t, tt.body.Body, post.Body)
		})
	}
}

// =============================================================================
// 404 Not Found Tests
// =============================================================================

func TestNonExistentRoute_Returns404(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "GET unknown path",
			method: http.MethodGet,
			path:   "/unknown",
		},
		{
			name:   "POST unknown path",
			method: http.MethodPost,
			path:   "/unknown",
		},
		{
			name:   "GET nested unknown path",
			method: http.MethodGet,
			path:   "/api/v1/unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(tt.method, tt.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	}
}

// =============================================================================
// Content-Type Header Tests
// =============================================================================

func TestJSONContentType_InResponses(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{
			name: "health endpoint",
			path: "/health",
		},
		{
			name: "users list",
			path: "/users/",
		},
		{
			name: "posts list",
			path: "/posts/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			contentType := resp.Header.Get("Content-Type")
			assert.Contains(t, contentType, "application/json")
		})
	}
}

// =============================================================================
// 405 Method Not Allowed Tests
// =============================================================================

func TestMethodNotAllowed_Returns405(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "DELETE on users list",
			method: http.MethodDelete,
			path:   "/users/",
		},
		{
			name:   "PUT on users list",
			method: http.MethodPut,
			path:   "/users/",
		},
		{
			name:   "POST on user detail",
			method: http.MethodPost,
			path:   "/users/1",
		},
		{
			name:   "DELETE on posts list",
			method: http.MethodDelete,
			path:   "/posts/",
		},
		{
			name:   "PUT on post detail",
			method: http.MethodPut,
			path:   "/posts/1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(tt.method, tt.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
		})
	}
}

// =============================================================================
// Invalid Path Parameter Tests
// =============================================================================

func TestInvalidPathParams_DocumentsCurrentBehavior(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{
			name: "non-numeric user ID",
			path: "/users/abc",
		},
		{
			name: "special characters in user ID",
			path: "/users/1;drop",
		},
		{
			name: "non-numeric post ID",
			path: "/posts/xyz",
		},
		{
			name: "empty-like user ID",
			path: "/users/null",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := setupApp()

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			// The current implementation doesn't validate path params,
			// so it returns 200 even with non-numeric IDs (parsed as 0).
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
}

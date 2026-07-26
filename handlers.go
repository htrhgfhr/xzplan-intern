package main

import (
	"strings" //a built-in library provided by Go (part of its standard library)
	// that gives you helper functions to search, modify, format, and manipulate text (strings).

	"github.com/labstack/echo/v4" // cz handlers.go needs "echo.Context" fct from the echo package
)

// functions:
// c.Param(): Reads from the URL (Extracts dynamic values directly from the web address path).
// c.Bind(): Reads from the Request Body (Parses JSON data sent by the client and converts it into a Go struct).
// c.JSON(): Sends a Response Back (Converts Go data structures into JSON and delivers it to the client with an HTTP status code).

// GET /api/users -> Returns list of all usernames (200 OK)
func GetUsers(c echo.Context) error {
	//c=name of the var, "echo.Context"= type of the var,
	// It serves two main purposes:
	// 1. reading input from the client like URL Parameters for ex: c.Param("username"): extracts dynamic parts of the URL...
	// 2. sending output back like JSON Responses for ex: c.JSON(200, data): converts your Go structs or maps into formatted JSON and sends it back with an HTTP status code.
	usernames, err := GetAllUsers() // from db.go
	if err != nil {
		return c.JSON(500, map[string]string{"error": err.Error()})
		// this sends 2 things: 1)HTTP response with a 500 Internal Server Error status code 2) JSON object containing the exact error
		// message string produced by Go (ex:{"error": "sqlite3: database is locked"})
	}

	// Transforms []string from db.go into [{"username": "alice"}, {"username": "bob"}]
	var users []map[string]string     //In Go, a map is a built-in data structure that stores data in key-value pairs.ex: "username":"alice"
	for _, uname := range usernames { //range returns 2 val: the index number (0,1..) (here, we dont care, put"_") and the item value ("alice", "bob"...) (=uname here).
		users = append(users, map[string]string{"username": uname}) //append: a built-in function used to add new elements.
	}

	return c.JSON(200, users)
	//c.JSON: Converts Go data structures into a formatted JSON string
	//200= HTTP Status Code sent in the response header
	//users= This is the Go variable holding your list of user maps ([]map[string]string)

}

// POST /api/users —> Creates a new user (201 Created)
func CreateUser(c echo.Context) error {
	var req struct {
		Username string `json:"username"` //li bl orange, 2smon tags
		//json:"username": Tells Echo: "Look for a JSON key named "username"
		// in the request body, and store its value into the Username Go field."
		Password string `json:"password"`
	}

	if err := c.Bind(&req); err != nil || req.Username == "" || req.Password == "" {
		return c.JSON(400, map[string]string{"error": "username and password are required"})
		//map[string]string: tells Go to "Create a single JSON object wrapped in curly braces {}."
		//ex: map[string]string{"error": "username and password are required"} -> {"error": "username and password are required"}
	}

	err := CreateUserDB(req.Username, req.Password)
	if err != nil {
		return c.JSON(400, map[string]string{"error": err.Error()})
	}

	return c.JSON(201, map[string]string{"message": "user created successfully"})
}

// DELETE /api/users/:username —> Deletes user by username (200 OK)
func DeleteUser(c echo.Context) error {
	username := c.Param("username")

	err := DeleteUserDB(username) //form db.go
	if err != nil {
		if strings.Contains(err.Error(), "user not found") {
			return c.JSON(404, map[string]string{"error": "user not found"})
		}
		return c.JSON(500, map[string]string{"error": err.Error()})
	}

	return c.JSON(200, map[string]string{"message": "user deleted successfully"})
}

// PUT /api/users/:username —> Updates user password (200 OK)
func UpdateUser(c echo.Context) error {
	username := c.Param("username")

	var req struct {
		Password string `json:"password"`
	}

	if err := c.Bind(&req); err != nil || req.Password == "" {
		return c.JSON(400, map[string]string{"error": "password is required"})
	}

	err := UpdateUserDB(username, req.Password)
	if err != nil {
		if strings.Contains(err.Error(), "user not found") {
			return c.JSON(404, map[string]string{"error": "user not found"})
		}
		return c.JSON(500, map[string]string{"error": err.Error()})
	}

	return c.JSON(200, map[string]string{"message": "user updated successfully"})
}

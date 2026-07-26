// By connecting your Echo routes (POST, GET, PUT, DELETE) to SQLite,
// you now have persistent data storage.
// Even if you shut down your Go server or restart your computer, the users you create through the API remain saved in users.db.
package main

import "github.com/labstack/echo/v4" // cz routes.go needs "echo.Echo" fct from the echo package

func Routes(e *echo.Echo) {
	//fct "Routes" that accepts a pointer to your Echo server instance (e).
	//This gives routes.go access to your server so it can attach routes to it.
	// listing
	e.GET("/api/users", GetUsers) //e.Action(Path, Destination), destination= which fct to run inside handlers.go
	//adding
	e.POST("/api/users", CreateUser)
	//deleting
	e.DELETE("/api/users/:username", DeleteUser) //:username: i replace by the username that i want to wirk on
	//updating data
	e.PUT("/api/users/:username", UpdateUser)
}

//When a client (like Postman or a browser) sends a request to your server, Routes() looks at two things:

//1. The HTTP Action (GET, POST, DELETE, PUT)

//2.The URL Path (e.g., /api/users or /api/users/alice)

//Then, it hands that request off to the exact function in handlers.go that knows how to process it.

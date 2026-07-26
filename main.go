package main

import (
	//A built-in library provided directly by Go
	//Provides basic logging functionality, specifically log.Fatal(err).
	// If InitDB fails to connect to SQLite or run migrations,
	// log.Fatal prints the exact error message and immediately stops execution before starting the web server.
	//automatically include the current date and time whenever an error or message is logged.
	//ex: 2026/07/25 18:46:10 database connection failed: file is locked
	"log"
	//it tells Go that: "Go download Version 4 of the Echo web framework from Labstack's GitHub repository and let me use its tools in this file"
	//An external(not built in b2alb Go) open-source (publicly available for anyone to view, use, modify, and contribute to on GitHub for free)
	// package created by Labstack (is the specific company/group that originally created the Echo library and maintains its official source code on GitHub)
	// that implements the Echo HTTP framework

	"github.com/labstack/echo/v4" // cz main.go needs "echo.New()" fct from the echo package
)

func main() {
	// 1. Initialize database (use exact function name InitDB)
	if err := InitDB("users.db"); err != nil {
		log.Fatal(err)
	}

	// 2. Create Echo instance (Create Web Server)
	e := echo.New()

	// 3. Register routes
	// Ketbina bl routes.go
	//Register Traffic Routes: Routes(e) connects your URLs (/api/users) and handlers (GetUsers, CreateUser, etc.) to e
	Routes(e)

	// 4. Start server on port 8080,= Open apartment door 8080 and deliver any web requests that arrive there directly to my Go app
	//WHY 8080?
	//When you visit a website on the internet, your browser automatically connects to port 80 by default without you typing it.
	//Port 80 requires administrator permissions: Operating systems (Windows, Mac, Linux) restrict port 80 so normal user programs can't mess with system services
	// Developers created 8080 as a popular, safe alternative to port 80 for local testing and development (localhost:8080).
	// It doesn't require administrator/root privileges to open.

	// e.Start(":8080")--> Turning On the Server
	//This opens port 8080 on your machine (localhost:8080) and starts listening for HTTP web requests (like GET, POST, PUT, DELETE).
	//It enters a permanent, running loop.
	// It stays open in your terminal, silently waiting for network traffic.
	// As long as it works, it never returns anything.

	//When it fails: If something prevents it from starting—like port 8080 already being used by another application—e.Start() stops immediately
	// and returns an error object.
	e.Logger.Fatal(e.Start(":8080")) //to start listennig: boots up the HTTP server on port 8080 to listen for incoming network traffic.
}

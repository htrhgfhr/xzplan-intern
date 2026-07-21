package main

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Initialize the database
	err := InitDB("users.db")
	if err != nil {
		log.Printf("failed to initialize database: %v\n", err)
		return
	}
	fmt.Println("DB initialized successfully")

	// 2. Create a user (Hash the password first)
	plainPassword := "secretPassword123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("failed to hash password: %v\n", err)
		return
	}

	err = CreateUser("alice", string(hashedPassword))
	if err != nil {
		log.Printf("failed to create user: %v\n", err)
		return
	}
	fmt.Println("User created: alice")

	// 3. Print all users
	users, err := GetAllUsers()
	if err != nil {
		log.Printf("failed to get all users: %v\n", err)
		return
	}
	fmt.Printf("All users: %v\n", users)

	// Live Task: Print user count
	count, err := GetUserCount()
	if err != nil {
		log.Printf("failed to get user count: %v\n", err)
		return
	}
	fmt.Printf("User count: %d\n", count)

	// 4. Update the user password (Hash the new password first)
	newPlainPassword := "newSecretPassword456"
	newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPlainPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("failed to hash new password: %v\n", err)
		return
	}

	err = UpdateUser("alice", string(newHashedPassword))
	if err != nil {
		log.Printf("failed to update user password: %v\n", err)
		return
	}
	fmt.Println("Password updated for: alice")

	// 5. Check if user exists
	exists, err := UserExists("alice")
	if err != nil {
		log.Printf("failed to check if user exists: %v\n", err)
		return
	}
	fmt.Printf("User exists: %v\n", exists)

	// 6. Delete the user
	err = DeleteUser("alice")
	if err != nil {
		log.Printf("failed to delete user: %v\n", err)
		return
	}
	fmt.Println("User deleted: alice")

	// 7. Print all users again (should be empty)
	users, err = GetAllUsers()
	if err != nil {
		log.Printf("failed to get all users: %v\n", err)
		return
	}
	fmt.Printf("All users: %v\n", users)
}

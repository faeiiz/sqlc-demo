package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"sqlcdemo/db"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()

	// Use database/sql with pgx
	dsn := "postgres://demo:demo@localhost:5432/demo?sslmode=disable"
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	defer sqlDB.Close()

	queries := db.New(sqlDB)

	// Insert a new user
	user, err := queries.CreateUser(ctx, db.CreateUserParams{
		Name:  "Alice",
		Email: "alice@example.com",
	})
	if err != nil {
		log.Fatal("cannot create user:", err)
	}
	fmt.Println("Inserted user:", user)

	// List all users
	users, err := queries.ListUsers(ctx)
	if err != nil {
		log.Fatal("cannot list users:", err)
	}
	fmt.Println("All users:")
	for _, u := range users {
		fmt.Printf("%d: %s <%s>\n", u.ID, u.Name, u.Email)
	}

	// Get user by ID
	u2, err := queries.GetUserByID(ctx, user.ID)
	if err != nil {
		log.Fatal("cannot get user by ID:", err)
	}
	fmt.Println("Fetched user by ID:", u2)
}

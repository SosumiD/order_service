package main

import (
	"context"
	"log"
	"os"
	"time"

	"example.com/order-service/internal/repository/postgres"
	"example.com/order-service/migrations"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		log.Fatal("usage: migrate up|down")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := postgres.Open(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(ctx, db, os.Args[1]); err != nil {
		log.Fatal(err)
	}
	log.Print("migration ", os.Args[1], " complete")
}

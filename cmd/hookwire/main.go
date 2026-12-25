package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/shivanshumangal007-dev/gohook/internal/store"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	postgresStore, err := store.NewPostgresStore(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer postgresStore.Close()

	log.Println("connected to PostgreSQL")
}

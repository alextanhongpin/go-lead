package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/alextanhongpin/go-lead/db"
	"github.com/alextanhongpin/go-lead/db/postgres"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	err := db.Migrate(dsn)
	if err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()
	pg := postgres.New(db)
	fmt.Println(pg.Sum(context.Background()))
}

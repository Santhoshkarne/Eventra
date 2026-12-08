
package main

import (

    "log"
    "time"

    "context"

    "github.com/Santhoshkarne/Eventra/internal/config"
    "github.com/Santhoshkarne/Eventra/internal/database"
)

func main() {
  log.Println("Starting Eventra...")
  cfg, err := config.Load()
   if err != nil {
        log.Fatalf("Failed to load configuration: %v", err)
    }
     log.Println("Configuration loaded successfully")

      ctx, cancel := context.WithTimeout(
        context.Background(),
        10*time.Second,
    )
    defer cancel()

    pool, err := database.NewPostgresPool(
        ctx,
        cfg.DatabaseURL(),
    )
    if err != nil {
        log.Fatalf("Database initialization failed: %v", err)
    }

    // Step 4: Close pool when the application exits
    defer pool.Close()

    log.Println("PostgreSQL connected successfully")
    log.Println("Database connection pool initialized")

    // Step 5: Execute a test query
    var databaseName string

    err = pool.QueryRow(
        ctx,
        "SELECT current_database()",
    ).Scan(&databaseName)

    if err != nil {
        log.Printf("Test query failed: %v", err)
        return
    }

    log.Printf("Connected database: %s", databaseName)
    log.Println("Eventra database setup completed")
}
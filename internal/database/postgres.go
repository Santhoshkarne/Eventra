package database

import(
	"context"
	 "fmt"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context,
    databaseURL string,)(*pgxpool.Pool, error){
poolConfig, err := pgxpool.ParseConfig(databaseURL)
    if err != nil {
        return nil, fmt.Errorf(
            "invalid PostgreSQL connection configuration",
        )
    }
	 poolConfig.MaxConns = 10
    poolConfig.MinConns = 2
    poolConfig.MaxConnLifetime = time.Hour
    poolConfig.MaxConnIdleTime = 30 * time.Minute
    poolConfig.HealthCheckPeriod = time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
    if err != nil {
        return nil, fmt.Errorf(
            "failed to create connection pool: %w", err,
        )
    }
if err := pool.Ping(ctx); err != nil {
        pool.Close()

        return nil, fmt.Errorf(
            "failed to connect to PostgreSQL: %w", err,
        )
    }

  
    return pool, nil
	}
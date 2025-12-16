package postgresql

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	"log"
	"time"
)

func ConnectClient(connectionString string) (*pgx.Conn, error) {
	client, err := pgx.Connect(context.Background(), connectionString)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.PgConn().Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	return client, err
}

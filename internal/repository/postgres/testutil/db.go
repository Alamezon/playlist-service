package testutil

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type TestDB struct {
	Pool *pgxpool.Pool
	DSN  string
	Stop func(ctx context.Context) error
}

func StartPostgres(ctx context.Context) (*TestDB, error) {
	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("playlist"),
		tcpostgres.WithUsername("playlist"),
		tcpostgres.WithPassword("playlist"),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = container.Terminate(ctx)
		return nil, fmt.Errorf("get connection string: %w", err)
	}

	// Убираем localhost/::1 сюрпризы — принудительно IPv4 loopback.
	dsn = strings.Replace(dsn, "localhost", "127.0.0.1", 1)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		_ = container.Terminate(ctx)
		return nil, fmt.Errorf("pgxpool new: %w", err)
	}

	// Ретраим ping подольше — это заменяет wait strategy.
	var pingErr error
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		pingErr = pool.Ping(pingCtx)
		cancel()
		if pingErr == nil {
			break
		}
		time.Sleep(700 * time.Millisecond)
	}
	if pingErr != nil {
		pool.Close()
		_ = container.Terminate(ctx)
		return nil, fmt.Errorf("db ping: %w", pingErr)
	}

	// goose работает через database/sql
	goose.SetDialect("postgres")
	migrationsDir := findMigrationsDir()

	stdDB, err := openStdDB(dsn)
	if err != nil {
		pool.Close()
		_ = container.Terminate(ctx)
		return nil, err
	}
	defer stdDB.Close()

	if err := goose.Up(stdDB, migrationsDir); err != nil {
		pool.Close()
		_ = container.Terminate(ctx)
		return nil, fmt.Errorf("goose up: %w", err)
	}

	return &TestDB{
		Pool: pool,
		DSN:  dsn,
		Stop: func(ctx context.Context) error {
			pool.Close()
			return container.Terminate(ctx)
		},
	}, nil
}

func findMigrationsDir() string {
	cwd, _ := os.Getwd()
	for i := 0; i < 6; i++ {
		try := filepath.Join(cwd, "migrations")
		if st, err := os.Stat(try); err == nil && st.IsDir() {
			return try
		}
		cwd = filepath.Dir(cwd)
	}
	return "migrations"
}

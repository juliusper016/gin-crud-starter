package database

import (
	"errors"
	"fmt"
	"net"
	"net/url"

	"gin-crud-starter/internal/config"

	"github.com/golang-migrate/migrate/v4"
)

func RunMigrations(cfg config.Config) error {
	databaseURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.PostgresUser, cfg.PostgresPass),
		Host:   net.JoinHostPort(cfg.PostgresHost, cfg.PostgresPort),
		Path:   cfg.PostgresDB,
	}

	query := url.Values{}
	query.Set("sslmode", cfg.PostgresSSL)
	query.Set("search_path", "public")
	databaseURL.RawQuery = query.Encode()

	migrator, err := migrate.New(
		"file://migrations",
		databaseURL.String(),
	)
	if err != nil {
		return fmt.Errorf("create migration runner: %w", err)
	}

	migrationErr := migrator.Up()
	sourceCloseErr, databaseCloseErr := migrator.Close()

	if migrationErr != nil && !errors.Is(migrationErr, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", migrationErr)
	}
	if sourceCloseErr != nil {
		return fmt.Errorf("close migration source: %w", sourceCloseErr)
	}
	if databaseCloseErr != nil {
		return fmt.Errorf("close migration database: %w", databaseCloseErr)
	}

	return nil
}

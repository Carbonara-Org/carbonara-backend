// Package postgres provides an Uber Fx module for PostgreSQL connection pooling.
// It uses pgxpool for high-performance, concurrency-safe connection management.
package postgres

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

// Module is the Fx module for PostgreSQL.
// It provides a *pgxpool.Pool to the dependency graph.
var Module = fx.Module("postgres",
	fx.Provide(
		NewPostgres,
	),
)

// Config holds configuration for the PostgreSQL connection.
// Individual fields provide production-grade configuration management.
type Config struct {
	// Host is the database server hostname or IP address.
	// Supports comma-separated hosts for High Availability (e.g., "host1,host2,host3").
	Host string `config:"postgres_host"`

	// Port is the database server port (default: 5432).
	Port int `config:"postgres_port"`

	// Username is the database user for authentication.
	Username string `config:"postgres_username"`

	// Password is the database user's password.
	Password string `config:"postgres_password"`

	// Database is the name of the database to connect to.
	Database string `config:"postgres_database"`

	// SSLMode specifies the SSL/TLS connection mode.
	// Valid values: disable, allow, prefer, require, verify-ca, verify-full.
	// Default: prefer
	SSLMode string `config:"postgres_sslmode"`

	// MaxConns is the maximum number of connections in the pool (default: 4).
	MaxConns int32 `config:"postgres_max_conns"`

	// MinConns is the minimum number of connections in the pool (default: 0).
	MinConns int32 `config:"postgres_min_conns"`

	// MaxConnLifetime is the maximum lifetime of a connection in seconds (default: 3600).
	MaxConnLifetime int `config:"postgres_max_conn_lifetime"`

	// MaxConnIdleTime is the maximum idle time of a connection in seconds (default: 1800).
	MaxConnIdleTime int `config:"postgres_max_conn_idle_time"`

	// ApplicationName is the name reported in pg_stat_activity (optional).
	ApplicationName string `config:"postgres_application_name"`
}

// NewPostgres creates a new PostgreSQL connection pool based on the provided configuration.
// It performs a connectivity check (Ping) during the Fx OnStart hook.
// The pool is automatically closed when the application shuts down.
func NewPostgres(lc fx.Lifecycle, cfg *Config) (*pgxpool.Pool, error) {
	// Return nil if essential config is missing (optional module usage)
	if cfg.Host == "" || cfg.Database == "" {
		return nil, nil
	}

	// Build connection string from individual fields
	connString := buildConnectionString(cfg)

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, err
	}

	// Apply pool configuration overrides if specified
	if cfg.MaxConns > 0 {
		poolConfig.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		poolConfig.MinConns = cfg.MinConns
	}
	if cfg.MaxConnLifetime > 0 {
		poolConfig.MaxConnLifetime = time.Duration(cfg.MaxConnLifetime) * time.Second
	}
	if cfg.MaxConnIdleTime > 0 {
		poolConfig.MaxConnIdleTime = time.Duration(cfg.MaxConnIdleTime) * time.Second
	}

	poolConfig.ConnConfig.Tracer = otelpgx.NewTracer()

	conn, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return conn.Ping(ctx)
		},
		OnStop: func(ctx context.Context) error {
			conn.Close()
			return nil
		},
	})

	return conn, nil
}

// buildConnectionString constructs a PostgreSQL connection string from individual config fields.
// Format: postgres://username:password@host:port/database?param=value
// Supports multi-host configurations for High Availability.
func buildConnectionString(cfg *Config) string {
	// Set default port if not specified
	port := cfg.Port
	if port == 0 {
		port = 5432
	}

	// URL-encode the password to handle special characters
	encodedPassword := url.QueryEscape(cfg.Password)

	// Build host:port pairs (supports comma-separated hosts for HA)
	hosts := strings.Split(cfg.Host, ",")
	var hostParts []string
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		if host != "" {
			hostParts = append(hostParts, fmt.Sprintf("%s:%d", host, port))
		}
	}
	hostString := strings.Join(hostParts, ",")

	// Build base connection string
	connString := fmt.Sprintf("postgres://%s:%s@%s/%s",
		cfg.Username,
		encodedPassword,
		hostString,
		cfg.Database,
	)

	// Build query parameters
	params := url.Values{}

	// Add SSL mode (default to "prefer" if not specified)
	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "prefer"
	}
	params.Set("sslmode", sslMode)

	// Add application name if specified
	if cfg.ApplicationName != "" {
		params.Set("application_name", cfg.ApplicationName)
	}

	// Append query parameters
	if len(params) > 0 {
		connString += "?" + params.Encode()
	}

	return connString
}

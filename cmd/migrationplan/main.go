package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tursodatabase/libsql-client-go/libsql"
)

type migration struct {
	version int64
	name    string
	path    string
}

func main() {
	migrationDir := strings.TrimSpace(
		os.Getenv("GOOSE_MIGRATION_DIR"),
	)

	if migrationDir == "" {
		migrationDir = "migrations"
	}

	mode := "plan"

	if len(os.Args) == 2 {
		mode = os.Args[1]
	} else if len(os.Args) > 2 {
		fatalf("usage: migrationplan [lint|plan]")
	}

	switch mode {
	case "lint", "plan":
	default:
		fatalf("unknown migrationplan mode %q", mode)
	}

	// Always validate files before connecting to a database.
	if err := lintMigrationDirectory(
		migrationDir,
	); err != nil {
		fatalf("migration safety check: %v", err)
	}

	fmt.Println("Migration safety checks passed.")

	if mode == "lint" {
		return
	}

	databaseURL := strings.TrimSpace(
		os.Getenv("TURSO_DATABASE_URL"),
	)

	authToken := strings.TrimSpace(
		os.Getenv("TURSO_AUTH_TOKEN"),
	)

	if databaseURL == "" {
		fatalf("TURSO_DATABASE_URL is required")
	}

	if authToken == "" {
		fatalf("TURSO_AUTH_TOKEN is required")
	}

	connector, err := libsql.NewConnector(
		databaseURL,
		libsql.WithAuthToken(authToken),
	)

	if err != nil {
		fatalf("configure Turso connector: %v", err)
	}

	db := sql.OpenDB(connector)
	defer db.Close()

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(0)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)

	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		fatalf("connect to Turso: %v", err)
	}

	current, err := currentVersion(ctx, db)

	if err != nil {
		fatalf(
			"read Goose migration version: %v",
			err,
		)
	}

	migrations, err := collectMigrations(
		migrationDir,
	)

	if err != nil {
		fatalf("collect migrations: %v", err)
	}

	if err := validateCurrentVersion(
		current,
		migrations,
	); err != nil {
		fatalf("migration version safety: %v", err)
	}

	fmt.Printf(
		"Current Goose version: %d\n",
		current,
	)

	pending := 0

	for _, m := range migrations {
		if m.version <= current {
			continue
		}

		contents, err := readBoundedFile(m.path)

		if err != nil {
			fatalf(
				"read migration %s: %v",
				m.name,
				err,
			)
		}

		up, err := upSQL(string(contents))

		if err != nil {
			fatalf(
				"parse migration %s: %v",
				m.name,
				err,
			)
		}

		pending++

		fmt.Printf(
			"\n--- pending migration %s ---\n%s",
			m.name,
			up,
		)

		if !strings.HasSuffix(up, "\n") {
			fmt.Println()
		}
	}

	if pending == 0 {
		fmt.Println("No pending migrations.")
		return
	}

	fmt.Printf(
		"\nPending migrations: %d\n",
		pending,
	)
}

func validateCurrentVersion(
	current int64,
	migrations []migration,
) error {
	if current < 0 {
		return fmt.Errorf(
			"invalid negative database version",
		)
	}

	if current == 0 {
		return nil
	}

	for _, migration := range migrations {
		if migration.version == current {
			return nil
		}
	}

	return fmt.Errorf(
		"database version %d is unknown to this release",
		current,
	)
}

func currentVersion(
	ctx context.Context,
	db *sql.DB,
) (int64, error) {
	var exists int

	err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*)
		 FROM sqlite_master
		 WHERE type = 'table'
		   AND name = 'goose_db_version'`,
	).Scan(&exists)

	if err != nil {
		return 0, err
	}

	if exists == 0 {
		return 0, nil
	}

	rows, err := db.QueryContext(
		ctx,
		`SELECT version_id, is_applied
		 FROM goose_db_version
		 ORDER BY id DESC`,
	)

	if err != nil {
		return 0, err
	}

	defer rows.Close()

	seen := make(map[int64]bool)

	var highest int64

	for rows.Next() {
		var version int64
		var applied bool

		if err := rows.Scan(
			&version,
			&applied,
		); err != nil {
			return 0, err
		}

		if version < 0 {
			return 0, fmt.Errorf(
				"invalid negative ledger version",
			)
		}

		if seen[version] {
			continue
		}

		seen[version] = true

		if len(seen) > maxMigrationFiles+1 {
			return 0, fmt.Errorf(
				"migration ledger exceeds version budget",
			)
		}

		if applied && version > highest {
			highest = version
		}
	}

	if err := rows.Err(); err != nil {
		return 0, err
	}

	// Check for holes rather than trusting a single maximum
	// version. A partially applied or manually edited ledger
	// must not be treated as a complete migration history.
	for version := int64(1); version <= highest; version++ {
		if version > maxMigrationFiles {
			return 0, fmt.Errorf(
				"database version exceeds migration budget",
			)
		}

		if !seen[version] {
			return 0, fmt.Errorf(
				"migration ledger is missing version %d",
				version,
			)
		}
	}

	// Goose normally applies migrations sequentially.
	// Verify that every current version through the maximum
	// still has its most recent state marked as applied.
	for version := int64(1); version <= highest; version++ {
		var applied bool

		err := db.QueryRowContext(
			ctx,
			`SELECT is_applied
			 FROM goose_db_version
			 WHERE version_id = ?
			 ORDER BY id DESC
			 LIMIT 1`,
			version,
		).Scan(&applied)

		if err != nil {
			return 0, err
		}

		if !applied {
			return 0, fmt.Errorf(
				"migration ledger contains unapplied version %d",
				version,
			)
		}
	}

	return highest, nil
}

func collectMigrations(
	dir string,
) ([]migration, error) {
	entries, err := os.ReadDir(dir)

	if err != nil {
		return nil, err
	}

	migrations := make(
		[]migration,
		0,
		min(len(entries), maxMigrationFiles),
	)

	seen := make(map[int64]string)

	for _, entry := range entries {
		if !strings.HasSuffix(
			entry.Name(),
			".sql",
		) {
			continue
		}

		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf(
				"migration %s is not a regular file",
				entry.Name(),
			)
		}

		if len(migrations) >= maxMigrationFiles {
			return nil, fmt.Errorf(
				"too many migration files",
			)
		}

		prefix, _, ok := strings.Cut(
			entry.Name(),
			"_",
		)

		if !ok {
			return nil, fmt.Errorf(
				"migration filename %q must start with <version>_",
				entry.Name(),
			)
		}

		version, err := strconv.ParseInt(
			prefix,
			10,
			64,
		)

		if err != nil || version <= 0 {
			return nil, fmt.Errorf(
				"migration filename %q has invalid version",
				entry.Name(),
			)
		}

		if prior, ok := seen[version]; ok {
			return nil, fmt.Errorf(
				"duplicate migration version %d in %q and %q",
				version,
				prior,
				entry.Name(),
			)
		}

		seen[version] = entry.Name()

		migrations = append(
			migrations,
			migration{
				version: version,
				name:    entry.Name(),
				path: filepath.Join(
					dir,
					entry.Name(),
				),
			},
		)
	}

	sort.Slice(
		migrations,
		func(i, j int) bool {
			return migrations[i].version <
				migrations[j].version
		},
	)

	return migrations, nil
}

func upSQL(contents string) (string, error) {
	const upMarker = "-- +goose Up"
	const downMarker = "-- +goose Down"

	up := strings.Index(contents, upMarker)

	if up < 0 {
		return "", fmt.Errorf(
			"missing %q marker",
			upMarker,
		)
	}

	body := contents[up+len(upMarker):]

	if down := strings.Index(
		body,
		downMarker,
	); down >= 0 {
		body = body[:down]
	}

	body = strings.TrimLeft(body, "\r\n")

	if strings.TrimSpace(body) == "" {
		return "", fmt.Errorf(
			"empty Up migration",
		)
	}

	return body, nil
}

func fatalf(
	format string,
	args ...any,
) {
	fmt.Fprintf(
		os.Stderr,
		format+"\n",
		args...,
	)

	os.Exit(1)
}

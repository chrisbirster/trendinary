package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdditiveMigrationPolicy(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			name: "new table",
			sql: `
				CREATE TABLE new_features (
					id TEXT PRIMARY KEY,
					name TEXT NOT NULL
				);
			`,
		},
		{
			name: "new table with foreign key",
			sql: `
				CREATE TABLE feature_memberships (
					id TEXT PRIMARY KEY,
					trend_id TEXT REFERENCES trend_entities(id)
						ON DELETE CASCADE
				);
			`,
		},
		{
			name: "nonunique index",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_trends_name
				ON trend_entities(canonical_name);
			`,
		},
		{
			name: "compound index",
			sql: `
				CREATE INDEX idx_example
				ON trend_snapshots(trend_key, observed_at DESC);
			`,
		},
		{
			name: "nullable column",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN description TEXT;
			`,
		},
		{
			name: "constant default",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN active INTEGER NOT NULL DEFAULT 1;
			`,
		},
		{
			name: "string default containing SQL words",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN note TEXT DEFAULT 'DROP TABLE';
			`,
		},
		{
			name: "escaped string",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN note TEXT DEFAULT 'It''s valid';
			`,
		},
		{
			name: "comments",
			sql: `
				-- Do not DROP TABLE.
				/* DELETE is not executed here. */
				CREATE INDEX idx_example
				ON trend_entities(slug);
			`,
		},
		{
			name: "mixed case",
			sql: `
				create index idx_example
				on trend_entities(slug);
			`,
		},
		{
			name: "multiple additive statements",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN description TEXT;

				CREATE INDEX idx_description
				ON trend_entities(description);
			`,
		},
		{
			name: "negative numeric default",
			sql: `
				ALTER TABLE trend_entities
				ADD COLUMN adjustment REAL DEFAULT -1.5;
			`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := lintAdditiveSQL(test.sql); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDestructiveMigrationPolicy(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{
			"drop table",
			"DROP TABLE trend_entities;",
		},
		{
			"drop index",
			"DROP INDEX idx_example;",
		},
		{
			"drop column",
			"ALTER TABLE trend_entities DROP COLUMN slug;",
		},
		{
			"rename table",
			"ALTER TABLE trend_entities RENAME TO renamed;",
		},
		{
			"rename column",
			"ALTER TABLE trend_entities RENAME COLUMN slug TO name;",
		},
		{
			"delete",
			"DELETE FROM trend_entities;",
		},
		{
			"update",
			"UPDATE trend_entities SET slug = 'changed';",
		},
		{
			"replace",
			"REPLACE INTO trend_entities VALUES ('one');",
		},
		{
			"insert",
			"INSERT INTO trend_entities VALUES ('one');",
		},
		{
			"unique index",
			"CREATE UNIQUE INDEX idx_unique ON trend_entities(slug);",
		},
		{
			"computed default",
			"ALTER TABLE trend_entities ADD COLUMN created TEXT DEFAULT CURRENT_TIMESTAMP;",
		},
		{
			"required column without default",
			"ALTER TABLE trend_entities ADD COLUMN required TEXT NOT NULL;",
		},
		{
			"required column with null default",
			"ALTER TABLE trend_entities ADD COLUMN required TEXT NOT NULL DEFAULT NULL;",
		},
		{
			"new uniqueness constraint",
			"ALTER TABLE trend_entities ADD COLUMN value TEXT UNIQUE;",
		},
		{
			"new check constraint",
			"ALTER TABLE trend_entities ADD COLUMN value INTEGER CHECK(value);",
		},
		{
			"new foreign key constraint",
			"ALTER TABLE trend_entities ADD COLUMN value TEXT REFERENCES signals(id);",
		},
		{
			"trigger",
			"CREATE TRIGGER destructive AFTER INSERT ON signals BEGIN DELETE FROM signals; END;",
		},
		{
			"pragma",
			"PRAGMA writable_schema = ON;",
		},
		{
			"vacuum",
			"VACUUM;",
		},
		{
			"attach",
			"ATTACH DATABASE 'other.db' AS other;",
		},
		{
			"transaction control",
			"COMMIT;",
		},
		{
			"create table as select",
			"CREATE TABLE copied AS SELECT * FROM signals;",
		},
		{
			"virtual table",
			"CREATE VIRTUAL TABLE search USING fts5(body);",
		},
		{
			"mixed safe and destructive",
			"CREATE INDEX idx_example ON signals(id); DROP TABLE signals;",
		},
		{
			"comment disguised destructive operation",
			"DROP /* comment */ TABLE signals;",
		},
		{
			"ledger alteration",
			"ALTER TABLE goose_db_version ADD COLUMN unexpected TEXT;",
		},
		{
			"system table alteration",
			"ALTER TABLE sqlite_master ADD COLUMN unexpected TEXT;",
		},
		{
			"unsupported quoted identifier",
			`ALTER TABLE "signals" ADD COLUMN description TEXT;`,
		},
		{
			"missing semicolon",
			"CREATE INDEX idx_example ON signals(id)",
		},
		{
			"unterminated comment",
			"/* unfinished",
		},
		{
			"unterminated string",
			"ALTER TABLE signals ADD COLUMN description TEXT DEFAULT 'unfinished;",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := lintAdditiveSQL(test.sql); err == nil {
				t.Fatalf(
					"unsafe SQL accepted: %s",
					test.sql,
				)
			}
		})
	}
}

func TestGooseUpAndDownSeparation(t *testing.T) {
	migration := `
-- +goose Up
CREATE INDEX idx_example ON signals(id);

-- +goose Down
DROP INDEX idx_example;
`

	up, err := strictUpSQL(migration)

	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(up, "DROP INDEX") {
		t.Fatal("Down SQL included in Up plan")
	}

	if err := lintAdditiveSQL(up); err != nil {
		t.Fatal(err)
	}
}

func TestUnsupportedGooseDirectives(t *testing.T) {
	for _, directive := range []string{
		"-- +goose NO TRANSACTION",
		"-- +goose StatementBegin",
		"-- +goose StatementEnd",
		"-- +goose ENVSUB ON",
		"-- +goose Unknown",
	} {
		t.Run(directive, func(t *testing.T) {
			migration := directive +
				"\n-- +goose Up\n" +
				"CREATE INDEX idx_example ON signals(id);\n"

			if _, err := strictUpSQL(migration); err == nil {
				t.Fatal("unsupported directive accepted")
			}
		})
	}
}

func TestDuplicateUpMarkerRejected(t *testing.T) {
	_, err := strictUpSQL(`
-- +goose Up
CREATE INDEX idx_example ON signals(id);

-- +goose Up
CREATE INDEX idx_second ON signals(author);
`)

	if err == nil {
		t.Fatal("duplicate Up marker accepted")
	}
}

func TestSQLBeforeUpRejected(t *testing.T) {
	_, err := strictUpSQL(`
DROP TABLE signals;

-- +goose Up
CREATE INDEX idx_example ON signals(id);
`)

	if err == nil {
		t.Fatal("SQL outside Up section accepted")
	}
}

func TestMigrationSQLByteBudget(t *testing.T) {
	input := strings.Repeat(
		"x",
		maxMigrationBytes+1,
	)

	if err := lintAdditiveSQL(input); err == nil {
		t.Fatal("oversized SQL accepted")
	}
}

func TestMigrationStatementBudget(t *testing.T) {
	input := strings.Repeat(
		"CREATE INDEX idx_example ON signals(id);",
		maxSQLStatements+1,
	)

	if err := lintAdditiveSQL(input); err == nil {
		t.Fatal("statement budget not enforced")
	}
}

func TestMigrationTokenBudget(t *testing.T) {
	input := "CREATE TABLE example (" +
		strings.Repeat(
			"column TEXT, ",
			maxSQLTokens,
		) +
		"last TEXT);"

	if err := lintAdditiveSQL(input); err == nil {
		t.Fatal("token budget not enforced")
	}
}

func copyMigrationFixture(t *testing.T) string {
	t.Helper()

	source := filepath.Join(
		"..",
		"..",
		"migrations",
	)

	target := t.TempDir()

	entries, err := os.ReadDir(source)

	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".sql") &&
			entry.Name() != "SHA256SUMS" {
			continue
		}

		data, err := os.ReadFile(
			filepath.Join(source, entry.Name()),
		)

		if err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(
			filepath.Join(target, entry.Name()),
			data,
			0600,
		); err != nil {
			t.Fatal(err)
		}
	}

	return target
}

func appendMigrationFixture(
	t *testing.T,
	dir string,
	name string,
	sql string,
) {
	t.Helper()

	data := []byte(sql)

	if err := os.WriteFile(
		filepath.Join(dir, name),
		data,
		0600,
	); err != nil {
		t.Fatal(err)
	}

	lockPath := filepath.Join(dir, "SHA256SUMS")

	file, err := os.OpenFile(
		lockPath,
		os.O_APPEND|os.O_WRONLY,
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, writeErr := file.WriteString(
		digestMigration(data) +
			"  " + name + "\n",
	)

	closeErr := file.Close()

	if writeErr != nil {
		t.Fatal(writeErr)
	}

	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestExistingMigrationDirectoryPasses(t *testing.T) {
	if err := lintMigrationDirectory(
		filepath.Join("..", "..", "migrations"),
	); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationHistoryTamperingRejected(t *testing.T) {
	dir := copyMigrationFixture(t)

	path := filepath.Join(
		dir,
		"00001_baseline.sql",
	)

	file, err := os.OpenFile(
		path,
		os.O_APPEND|os.O_WRONLY,
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = file.WriteString(
		"\n-- unexpected edit\n",
	)

	if err != nil {
		file.Close()
		t.Fatal(err)
	}

	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	if err := lintMigrationDirectory(dir); err == nil {
		t.Fatal("modified history accepted")
	}
}

func TestMigrationDeletionRejected(t *testing.T) {
	dir := copyMigrationFixture(t)

	if err := os.Remove(
		filepath.Join(
			dir,
			"00004_signal_membership_index.sql",
		),
	); err != nil {
		t.Fatal(err)
	}

	if err := lintMigrationDirectory(dir); err == nil {
		t.Fatal("deleted migration accepted")
	}
}

func TestUnregisteredMigrationRejected(t *testing.T) {
	dir := copyMigrationFixture(t)

	err := os.WriteFile(
		filepath.Join(dir, "00006_unregistered.sql"),
		[]byte(
			"-- +goose Up\n"+
				"CREATE INDEX idx_example ON signals(id);\n",
		),
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := lintMigrationDirectory(dir); err == nil {
		t.Fatal("unregistered migration accepted")
	}
}

func TestRegisteredAdditiveMigrationAccepted(t *testing.T) {
	dir := copyMigrationFixture(t)

	appendMigrationFixture(
		t,
		dir,
		"00006_add_description.sql",
		`-- +goose Up
ALTER TABLE trend_entities ADD COLUMN description TEXT;
`,
	)

	if err := lintMigrationDirectory(dir); err != nil {
		t.Fatal(err)
	}
}

func TestChecksumCannotAuthorizeDestructiveMigration(t *testing.T) {
	dir := copyMigrationFixture(t)

	appendMigrationFixture(
		t,
		dir,
		"00006_destructive.sql",
		`-- +goose Up
DROP TABLE signals;
`,
	)

	if err := lintMigrationDirectory(dir); err == nil {
		t.Fatal("valid checksum bypassed SQL safety policy")
	}
}

func TestNonSequentialMigrationRejected(t *testing.T) {
	dir := copyMigrationFixture(t)

	appendMigrationFixture(
		t,
		dir,
		"00007_skip_version.sql",
		`-- +goose Up
CREATE INDEX idx_example ON signals(id);
`,
	)

	if err := lintMigrationDirectory(dir); err == nil {
		t.Fatal("migration version gap accepted")
	}
}

func TestUnknownDatabaseVersionRejected(t *testing.T) {
	migrations := []migration{
		{version: 1},
		{version: 2},
		{version: 3},
	}

	if err := validateCurrentVersion(
		4,
		migrations,
	); err == nil {
		t.Fatal("unknown database version accepted")
	}
}

func TestKnownDatabaseVersionsAccepted(t *testing.T) {
	migrations := []migration{
		{version: 1},
		{version: 2},
		{version: 3},
	}

	for version := int64(0); version <= 3; version++ {
		if err := validateCurrentVersion(
			version,
			migrations,
		); err != nil {
			t.Fatalf(
				"version %d: %v",
				version,
				err,
			)
		}
	}
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	legacyMigrationVersion = 5
	maxMigrationBytes      = 1 << 20
	maxMigrationFiles      = 256
	maxSQLStatements       = 256
	maxSQLTokens           = 32768
)

type migrationLock struct {
	Name   string
	Digest string
}

var migrationFilename = regexp.MustCompile(
	`^[0-9]+_[a-zA-Z0-9_-]+\.sql$`,
)

var simpleIdentifier = regexp.MustCompile(
	`^[a-zA-Z_][a-zA-Z0-9_]*$`,
)

var numericConstant = regexp.MustCompile(
	`^-?[0-9]+(\.[0-9]+)?$`,
)

func readBoundedFile(
	path string,
) ([]byte, error) {
	info, err := os.Lstat(path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf(
			"%s is not a regular file",
			path,
		)
	}

	if info.Size() > maxMigrationBytes {
		return nil, fmt.Errorf(
			"%s exceeds migration byte budget",
			path,
		)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	if len(data) > maxMigrationBytes {
		return nil, fmt.Errorf(
			"%s exceeds migration byte budget",
			path,
		)
	}

	return data, nil
}

func digestMigration(
	data []byte,
) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

func readMigrationLock(
	dir string,
) (map[string]migrationLock, error) {
	data, err := readBoundedFile(
		filepath.Join(dir, "SHA256SUMS"),
	)

	if err != nil {
		return nil, err
	}

	out := map[string]migrationLock{}

	for _, line := range strings.Split(
		string(data),
		"\n",
	) {
		line = strings.TrimSpace(line)

		if line == "" ||
			strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) != 2 {
			return nil, fmt.Errorf(
				"invalid migration lock entry",
			)
		}

		digest, name := fields[0], fields[1]

		decoded, err :=
			hex.DecodeString(digest)

		if err != nil ||
			len(decoded) != sha256.Size {
			return nil, fmt.Errorf(
				"invalid SHA-256 for %s",
				name,
			)
		}

		if !migrationFilename.MatchString(name) {
			return nil, fmt.Errorf(
				"invalid locked migration name %q",
				name,
			)
		}

		if _, exists := out[name]; exists {
			return nil, fmt.Errorf(
				"duplicate locked migration %s",
				name,
			)
		}

		out[name] = migrationLock{
			Name:   name,
			Digest: strings.ToLower(digest),
		}

		if len(out) > maxMigrationFiles {
			return nil, fmt.Errorf(
				"migration lock exceeds file budget",
			)
		}
	}

	return out, nil
}

// lintMigrationDirectory validates immutable history
// and enforces the additive policy for all post-v0.7.0
// migrations.
//
// A checksum entry never bypasses the additive policy
// for a migration newer than the grandfathered history.
func lintMigrationDirectory(
	dir string,
) error {
	migrations, err := collectMigrations(dir)

	if err != nil {
		return err
	}

	if len(migrations) == 0 ||
		len(migrations) > maxMigrationFiles {
		return fmt.Errorf(
			"invalid migration count: %d",
			len(migrations),
		)
	}

	locked, err := readMigrationLock(dir)

	if err != nil {
		return fmt.Errorf(
			"read immutable migration history: %w",
			err,
		)
	}

	seen := map[string]bool{}

	for index, migration := range migrations {
		wantVersion := int64(index + 1)

		if migration.version != wantVersion {
			return fmt.Errorf(
				"migration %s: expected sequential version %d",
				migration.name,
				wantVersion,
			)
		}

		if !migrationFilename.MatchString(
			migration.name,
		) {
			return fmt.Errorf(
				"invalid migration filename %s",
				migration.name,
			)
		}

		data, err := readBoundedFile(
			migration.path,
		)

		if err != nil {
			return err
		}

		entry, exists := locked[migration.name]

		if !exists {
			return fmt.Errorf(
				"migration %s is missing from SHA256SUMS",
				migration.name,
			)
		}

		seen[migration.name] = true

		if digestMigration(data) != entry.Digest {
			return fmt.Errorf(
				"immutable migration changed: %s",
				migration.name,
			)
		}

		if migration.version <=
			legacyMigrationVersion {
			continue
		}

		up, err := strictUpSQL(string(data))

		if err != nil {
			return fmt.Errorf(
				"migration %s: %w",
				migration.name,
				err,
			)
		}

		if err := lintAdditiveSQL(up); err != nil {
			return fmt.Errorf(
				"migration %s: %w",
				migration.name,
				err,
			)
		}
	}

	if len(migrations) <
		legacyMigrationVersion {
		return fmt.Errorf(
			"historical migrations are missing",
		)
	}

	for name := range locked {
		if !seen[name] {
			return fmt.Errorf(
				"locked migration was removed: %s",
				name,
			)
		}
	}

	return nil
}

// strictUpSQL accepts conventional transactional Goose SQL.
//
// Additional Goose directives, including NO TRANSACTION,
// StatementBegin and environment substitution, require
// a separate reviewed policy extension.
func strictUpSQL(
	contents string,
) (string, error) {
	var body strings.Builder

	inUp := false
	inDown := false
	seenUp := false

	for _, line := range strings.Split(
		contents,
		"\n",
	) {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(
			strings.ToLower(trimmed),
			"-- +goose",
		) {
			switch trimmed {
			case "-- +goose Up":
				if seenUp || inDown {
					return "", fmt.Errorf(
						"duplicate or misplaced Up marker",
					)
				}

				seenUp = true
				inUp = true

			case "-- +goose Down":
				if !seenUp || inDown {
					return "", fmt.Errorf(
						"misplaced Down marker",
					)
				}

				inUp = false
				inDown = true

			default:
				return "", fmt.Errorf(
					"unsupported Goose directive: %s",
					trimmed,
				)
			}

			continue
		}

		if !seenUp &&
			trimmed != "" &&
			!strings.HasPrefix(trimmed, "--") {
			return "", fmt.Errorf(
				"SQL before Up marker",
			)
		}

		if inUp {
			body.WriteString(line)
			body.WriteByte('\n')
		}
	}

	if !seenUp ||
		strings.TrimSpace(body.String()) == "" {
		return "", fmt.Errorf(
			"missing or empty Up migration",
		)
	}

	return body.String(), nil
}

// tokenizeSQL recognizes comments, string literals,
// identifiers, and basic SQL punctuation.
//
// Quoted strings are retained as a single token;
// their contents are never interpreted as SQL commands.
//
// Unsupported syntax fails closed.
func tokenizeSQL(
	input string,
) ([][]string, error) {
	if len(input) > maxMigrationBytes {
		return nil, fmt.Errorf(
			"SQL exceeds byte budget",
		)
	}

	var statements [][]string
	var tokens []string

	totalTokens := 0

	add := func(value string) error {
		totalTokens++

		if totalTokens > maxSQLTokens {
			return fmt.Errorf(
				"SQL exceeds token budget",
			)
		}

		tokens = append(tokens, value)

		return nil
	}

	for i := 0; i < len(input); {
		ch := input[i]

		if strings.ContainsRune(
			" \r\n\t",
			rune(ch),
		) {
			i++
			continue
		}

		if strings.HasPrefix(
			input[i:],
			"--",
		) {
			end := strings.IndexByte(
				input[i:],
				'\n',
			)

			if end < 0 {
				break
			}

			i += end + 1
			continue
		}

		if strings.HasPrefix(
			input[i:],
			"/*",
		) {
			end := strings.Index(
				input[i+2:],
				"*/",
			)

			if end < 0 {
				return nil, fmt.Errorf(
					"unterminated SQL comment",
				)
			}

			i += end + 4
			continue
		}

		if ch == ';' {
			if len(tokens) > 0 {
				statements = append(
					statements,
					tokens,
				)

				tokens = nil
			}

			if len(statements) >
				maxSQLStatements {
				return nil, fmt.Errorf(
					"SQL exceeds statement budget",
				)
			}

			i++
			continue
		}

		if ch == '\'' {
			start := i
			i++
			closed := false

			for i < len(input) {
				if input[i] != '\'' {
					i++
					continue
				}

				if i+1 < len(input) &&
					input[i+1] == '\'' {
					i += 2
					continue
				}

				i++
				closed = true
				break
			}

			if !closed {
				return nil, fmt.Errorf(
					"unterminated SQL string",
				)
			}

			if err := add(
				input[start:i],
			); err != nil {
				return nil, err
			}

			continue
		}

		if strings.ContainsRune(
			"(),",
			rune(ch),
		) {
			if err := add(
				string(ch),
			); err != nil {
				return nil, err
			}

			i++
			continue
		}

		start := i

		for i < len(input) {
			c := input[i]

			if (c >= 'a' && c <= 'z') ||
				(c >= 'A' && c <= 'Z') ||
				(c >= '0' && c <= '9') ||
				c == '_' ||
				c == '.' ||
				c == '-' {

				if strings.HasPrefix(
					input[i:],
					"--",
				) {
					break
				}

				i++
				continue
			}

			break
		}

		if i == start {
			return nil, fmt.Errorf(
				"unsupported SQL character %q",
				ch,
			)
		}

		if err := add(
			strings.ToUpper(
				input[start:i],
			),
		); err != nil {
			return nil, err
		}
	}

	if len(tokens) != 0 {
		return nil, fmt.Errorf(
			"SQL statements must end with semicolons",
		)
	}

	if len(statements) == 0 {
		return nil, fmt.Errorf(
			"no SQL statements found",
		)
	}

	return statements, nil
}

func startsWithTokens(
	values []string,
	prefix ...string,
) bool {
	if len(values) < len(prefix) {
		return false
	}

	for i, token := range prefix {
		if values[i] != token {
			return false
		}
	}

	return true
}

func skipIfNotExists(
	tokens []string,
) []string {
	if startsWithTokens(
		tokens,
		"IF", "NOT", "EXISTS",
	) {
		return tokens[3:]
	}

	return tokens
}

func allowedIdentifier(
	value string,
) bool {
	return simpleIdentifier.MatchString(value) &&
		!strings.HasPrefix(value, "SQLITE_") &&
		value != "GOOSE_DB_VERSION"
}

func allowedColumnType(
	value string,
) bool {
	switch value {
	case "TEXT", "INTEGER", "REAL",
		"BLOB", "NUMERIC":
		return true
	default:
		return false
	}
}

func constantDefault(
	value string,
) bool {
	if strings.HasPrefix(value, "'") &&
		strings.HasSuffix(value, "'") {
		return true
	}

	switch value {
	case "NULL", "TRUE", "FALSE":
		return true
	}

	return numericConstant.MatchString(value)
}

// lintAddedColumn uses a deliberately narrow grammar.
// New constraints or computed defaults on existing
// tables require separate migration review.
func lintAddedColumn(
	tokens []string,
) error {
	if len(tokens) < 2 ||
		!allowedIdentifier(tokens[0]) ||
		!allowedColumnType(tokens[1]) {
		return fmt.Errorf(
			"unsupported added column definition",
		)
	}

	tokens = tokens[2:]

	notNull := false
	hasDefault := false
	defaultValue := ""

	for len(tokens) > 0 {
		switch {
		case startsWithTokens(
			tokens,
			"NOT", "NULL",
		):
			if notNull {
				return fmt.Errorf(
					"duplicate NOT NULL",
				)
			}

			notNull = true
			tokens = tokens[2:]

		case startsWithTokens(
			tokens,
			"NULL",
		):
			tokens = tokens[1:]

		case startsWithTokens(
			tokens,
			"DEFAULT",
		):
			if hasDefault ||
				len(tokens) < 2 ||
				!constantDefault(tokens[1]) {
				return fmt.Errorf(
					"nonconstant or invalid default",
				)
			}

			hasDefault = true
			defaultValue = tokens[1]
			tokens = tokens[2:]

		default:
			return fmt.Errorf(
				"unsupported added-column constraint",
			)
		}
	}

	if notNull &&
		(!hasDefault || defaultValue == "NULL") {
		return fmt.Errorf(
			"NOT NULL column requires a non-NULL constant default",
		)
	}

	return nil
}

func lintCreateIndex(
	tokens []string,
) error {
	tokens = skipIfNotExists(tokens)

	if len(tokens) < 6 ||
		!allowedIdentifier(tokens[0]) ||
		tokens[1] != "ON" ||
		!allowedIdentifier(tokens[2]) ||
		tokens[3] != "(" ||
		tokens[len(tokens)-1] != ")" {
		return fmt.Errorf(
			"unsupported CREATE INDEX syntax",
		)
	}

	columns := tokens[4 : len(tokens)-1]

	for len(columns) > 0 {
		if !allowedIdentifier(columns[0]) {
			return fmt.Errorf(
				"unsupported index expression",
			)
		}

		columns = columns[1:]

		if len(columns) > 0 &&
			(columns[0] == "ASC" ||
				columns[0] == "DESC") {
			columns = columns[1:]
		}

		if len(columns) == 0 {
			return nil
		}

		if columns[0] != "," ||
			len(columns) == 1 {
			return fmt.Errorf(
				"invalid index column list",
			)
		}

		columns = columns[1:]
	}

	return fmt.Errorf(
		"empty index column list",
	)
}

func lintCreateTable(
	tokens []string,
) error {
	tokens = skipIfNotExists(tokens)

	if len(tokens) < 4 ||
		!allowedIdentifier(tokens[0]) ||
		tokens[1] != "(" ||
		tokens[len(tokens)-1] != ")" {
		return fmt.Errorf(
			"unsupported CREATE TABLE syntax",
		)
	}

	depth := 0

	for i, token := range tokens[1:] {
		switch token {
		case "(":
			depth++

		case ")":
			depth--

			if depth < 0 ||
				(depth == 0 &&
					i != len(tokens)-2) {
				return fmt.Errorf(
					"invalid CREATE TABLE parentheses",
				)
			}

		case "SELECT", "ATTACH", "DETACH",
			"PRAGMA", "VACUUM", "TRIGGER":
			return fmt.Errorf(
				"unsupported CREATE TABLE operation %s",
				token,
			)
		}
	}

	if depth != 0 {
		return fmt.Errorf(
			"unbalanced CREATE TABLE definition",
		)
	}

	// SQLite and Goose still perform full syntax
	// validation and migration execution tests.
	return nil
}

func lintAdditiveStatement(
	tokens []string,
) error {
	switch {
	case startsWithTokens(
		tokens,
		"CREATE", "TABLE",
	):
		return lintCreateTable(tokens[2:])

	case startsWithTokens(
		tokens,
		"CREATE", "INDEX",
	):
		return lintCreateIndex(tokens[2:])

	case len(tokens) >= 5 &&
		startsWithTokens(
			tokens,
			"ALTER", "TABLE",
		) &&
		allowedIdentifier(tokens[2]) &&
		tokens[3] == "ADD":

		column := tokens[4:]

		if len(column) > 0 &&
			column[0] == "COLUMN" {
			column = column[1:]
		}

		return lintAddedColumn(column)

	default:
		return fmt.Errorf(
			"statement is not an approved additive migration",
		)
	}
}

func lintAdditiveSQL(
	input string,
) error {
	statements, err := tokenizeSQL(input)

	if err != nil {
		return err
	}

	for i, statement := range statements {
		if err := lintAdditiveStatement(
			statement,
		); err != nil {
			return fmt.Errorf(
				"statement %d: %w",
				i+1,
				err,
			)
		}
	}

	return nil
}

func migrationVersionFromName(
	name string,
) (int64, error) {
	if !migrationFilename.MatchString(name) {
		return 0, fmt.Errorf(
			"invalid migration filename",
		)
	}

	prefix, _, _ := strings.Cut(name, "_")

	return strconv.ParseInt(prefix, 10, 64)
}

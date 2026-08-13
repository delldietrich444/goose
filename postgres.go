package goose

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
)

// PostgresDialect struct
type PostgresDialect struct {
	schema string
	mu     sync.RWMutex
}

func (d *PostgresDialect) resolveSchema(db *sql.DB) error {
	d.mu.RLock()
	if d.schema != "" {
		d.mu.RUnlock()
		return nil
	}
	d.mu.RUnlock()

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.schema != "" {
		return nil
	}

	var schema string
	err := db.QueryRow("SELECT current_schema();").Scan(&schema)
	if err != nil {
		return err
	}
	d.schema = schema
	return nil
}

func (d *PostgresDialect) tableName() string {
	d.mu.RLock()
	schema := d.schema
	d.mu.RUnlock()

	if strings.Contains(tableName, ".") {
		parts := strings.SplitN(tableName, ".", 2)
		return fmt.Sprintf("%q.%q", parts[0], parts[1])
	}
	if schema != "" {
		return fmt.Sprintf("%q.%q", schema, tableName)
	}
	return fmt.Sprintf("%q", tableName)
}

// CreateVersionTableSQL returns the SQL to create the db version table.
func (d *PostgresDialect) CreateVersionTableSQL() string {
	return fmt.Sprintf(`CREATE TABLE %s (
		id serial NOT NULL,
		version_id bigint NOT NULL,
		is_applied boolean NOT NULL,
		tstamp timestamp without time zone default now(),
		PRIMARY KEY(id)
	);`, d.tableName())
}

// InsertVersionSQL returns the SQL to insert a version into the db version table.
func (d *PostgresDialect) InsertVersionSQL() string {
	return fmt.Sprintf("INSERT INTO %s (version_id, is_applied) VALUES ($1, $2);", d.tableName())
}

// DeleteVersionSQL returns the SQL to delete a version from the db version table.
func (d *PostgresDialect) DeleteVersionSQL() string {
	return fmt.Sprintf("DELETE FROM %s WHERE version_id=$1;", d.tableName())
}

// GetMigrationSQL returns the SQL to get a migration by version.
func (d *PostgresDialect) GetMigrationSQL() string {
	return fmt.Sprintf("SELECT is_applied FROM %s WHERE version_id=$1 ORDER BY id DESC LIMIT 1;", d.tableName())
}

// dbVersionQuery returns the SQL to profile the db version table.
func (d *PostgresDialect) dbVersionQuery(db *sql.DB) string {
	_ = d.resolveSchema(db)
	return fmt.Sprintf("SELECT version_id, is_applied from %s ORDER BY id DESC", d.tableName())
}

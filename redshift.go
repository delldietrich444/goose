package goose

import (
	"database/sql"
	"fmt"
)

// RedshiftDialect struct
type RedshiftDialect struct {
	PostgresDialect
}

// CreateVersionTableSQL returns the SQL to create the db version table.
func (d *RedshiftDialect) CreateVersionTableSQL() string {
	return fmt.Sprintf(`CREATE TABLE %s (
		id integer NOT NULL,
		version_id bigint NOT NULL,
		is_applied boolean NOT NULL,
		tstamp timestamp without time zone default sysdate,
		PRIMARY KEY(id)
	);`, d.tableName())
}

// InsertVersionSQL returns the SQL to insert a version into the db version table.
func (d *RedshiftDialect) InsertVersionSQL() string {
	return fmt.Sprintf("INSERT INTO %s (version_id, is_applied) VALUES ($1, $2);", d.tableName())
}

// DeleteVersionSQL returns the SQL to delete a version from the db version table.
func (d *RedshiftDialect) DeleteVersionSQL() string {
	return fmt.Sprintf("DELETE FROM %s WHERE version_id=$1;", d.tableName())
}

// GetMigrationSQL returns the SQL to get a migration by version.
func (d *RedshiftDialect) GetMigrationSQL() string {
	return fmt.Sprintf("SELECT is_applied FROM %s WHERE version_id=$1 ORDER BY id DESC LIMIT 1;", d.tableName())
}

// dbVersionQuery returns the SQL to profile the db version table.
func (d *RedshiftDialect) dbVersionQuery(db *sql.DB) string {
	_ = d.resolveSchema(db)
	return fmt.Sprintf("SELECT version_id, is_applied from %s ORDER BY id DESC", d.tableName())
}

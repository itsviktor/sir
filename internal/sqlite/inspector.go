package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	"github.com/itsviktor/sir/internal/schema"
	"github.com/itsviktor/sir/internal/utils"
	_ "modernc.org/sqlite"
)

//go:embed sqlite_setup.sql
var setupSQL string

type Inspector struct{}

func NewInspector() *Inspector {
	return &Inspector{}
}

func connect(ctx context.Context, filename string) (*sql.DB, error) {
	dsn := "file:" + filename +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=busy_timeout(5000)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	return db, nil
}

func getTableNames(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_schema WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("query sqlite tables: %w", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("scan sqlite table name: %w", err)
		}
		names = append(names, n)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite rows: %w", err)
	}

	return names, nil
}

type sqliteColumn struct {
	Name       string
	Type       string
	NotNull    bool
	PrimaryKey bool
	PKIndex    int
	Default    *string
}

func getTableColumns(ctx context.Context, db *sql.DB, name string) ([]sqliteColumn, error) {
	rows, err := db.QueryContext(ctx, `SELECT name, type, "notnull", dflt_value, pk FROM pragma_table_info(?) ORDER BY cid`, name)
	if err != nil {
		return nil, fmt.Errorf("query sqlite table \"%s\" columns: %w", name, err)
	}
	defer rows.Close()

	var columns []sqliteColumn
	for rows.Next() {
		var c sqliteColumn
		var notNull, pk int
		if err := rows.Scan(&c.Name, &c.Type, &notNull, &c.Default, &pk); err != nil {
			return nil, fmt.Errorf("scan sqlite column of table \"%s\": %w", name, err)
		}

		c.NotNull = notNull != 0
		c.PKIndex = pk
		c.PrimaryKey = pk > 0

		columns = append(columns, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite rows: %w", err)
	}

	return columns, nil
}

func (i *Inspector) Inspect(ctx context.Context, databaseName string) (map[string]*schema.Table, error) {
	db, err := connect(ctx, databaseName)
	if err != nil {
		utils.Fatal(err.Error())
	}

	tableNames, err := getTableNames(ctx, db)
	if err != nil {
		return nil, err
	}

	tables := make(map[string]*schema.Table, len(tableNames))
	for _, name := range tableNames {
		sqliteColumns, err := getTableColumns(ctx, db, name)
		if err != nil {
			return nil, err
		}

		columns := make(map[string]*schema.Column, len(sqliteColumns))
		for _, column := range sqliteColumns {
			columns[column.Name] = schema.NewColumn(column.Name, column.Type, column.NotNull, column.PrimaryKey, column.Default)
		}

		tables[name] = schema.NewTable(name, columns)
	}

	return tables, nil
}

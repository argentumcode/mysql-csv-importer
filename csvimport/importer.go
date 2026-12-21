package csvimport

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/jmoiron/sqlx"
)

type CSVImporter struct {
	// Delete table data before import CSV file
	Delete bool
	// Do not commit transaction
	DryRun bool
	// NullValue marks fields to insert as SQL NULL. A nil pointer disables conversion.
	NullValue *string
}

func NewCSVImporter() *CSVImporter {
	return &CSVImporter{}
}

func (c *CSVImporter) fieldValue(value string) any {
	if c.NullValue != nil && value == *c.NullValue {
		return nil
	}
	return value
}

func (c *CSVImporter) Import(ctx context.Context, out io.Writer, db *sqlx.DB, tableName string, csvRecords [][]string) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if c.Delete {
		res, err := tx.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", tableName))
		if err != nil {
			return fmt.Errorf("delete table data: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("get affected rows: %w", err)
		}
		_, _ = fmt.Fprintf(out, "Deleted %d rows from table '%s'\n", affected, tableName)
	}

	// First row must be column names
	columns := csvRecords[0]
	csvRecords = csvRecords[1:]
	BULK_SIZE := 100
	placeholder := ""
	for i := 0; i < len(columns); i++ {
		placeholder += "?"
		if i != len(columns)-1 {
			placeholder += ","
		}
	}
	insertedRows := 0
	for i := 0; i < len(csvRecords); i += BULK_SIZE {
		query := fmt.Sprintf("INSERT INTO %s (%s) VALUES ", tableName, strings.Join(columns, ","))
		var values []any
		for _, record := range csvRecords[i:min(i+BULK_SIZE, len(csvRecords))] {
			query += fmt.Sprintf("(%s),", placeholder)
			for _, v := range record {
				values = append(values, c.fieldValue(v))
			}
		}
		query = query[:len(query)-1]
		res, err := tx.ExecContext(ctx, query, values...)
		if err != nil {
			return fmt.Errorf("insert data: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("get affected rows: %w", err)
		}
		insertedRows += int(affected)
	}
	_, _ = fmt.Fprintf(out, "Inserted %d rows to table '%s'\n", insertedRows, tableName)

	if !c.DryRun {
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit transaction: %w", err)
		}
	}

	return nil
}

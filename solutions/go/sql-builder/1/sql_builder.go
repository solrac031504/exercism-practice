package sqlbuilder

import (
	"fmt";
	"strings"
)

// ColumnValue represents a single database column and its corresponding value
// to be used in SQL INSERT statements.
type ColumnValue struct {
	Column string
	Value  string
}

// BuildSelectQuery generates a valid SQL SELECT query for the specified table and columns.
// If the columns slice is empty or nil, it defaults to the wildcard "*".
func BuildSelectQuery(table string, columns []string) string {
	var query strings.Builder
	query.WriteString("SELECT ")
	
	if columns == nil || len(columns) == 0 {
		query.WriteString("*")
	} else {
		for i, column := range columns {
			if i == len(columns) - 1{
				query.WriteString(column)
			} else {
				query.WriteString(fmt.Sprintf("%s, ", column))
			}
		}
	}

	query.WriteString(fmt.Sprintf(" FROM %s;", table))
	return query.String()
}

// BuildBatchInserts generates a slice of individual SQL INSERT statements for the provided rows.
// Empty rows are skipped, and values must be enclosed in single quotes.
func BuildBatchInserts(table string, rows [][]ColumnValue) []string {
	queries := []string{}

	if rows == nil || len(rows) == 0 {
		return queries
	}
	
	baseInsert := fmt.Sprintf("INSERT INTO %s ", table)

	for _, row := range rows {
		var query strings.Builder
		query.WriteString(baseInsert)

		var columns strings.Builder
		var values strings.Builder

		if row == nil || len(row) == 0 {
			continue
		}

		for j, col := range row {
			if j == len(row) - 1 {
				columns.WriteString(col.Column)
				values.WriteString(fmt.Sprintf("'%s'", col.Value))
			} else {
				columns.WriteString(fmt.Sprintf("%s, ", col.Column))
				values.WriteString(fmt.Sprintf("'%s', ", col.Value))
			}
		}

		query.WriteString(fmt.Sprintf("(%s) VALUES (%s);", columns.String(), values.String()))
		queries = append(queries, query.String())
	}

	return queries
}

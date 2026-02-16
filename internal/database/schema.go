package database

import (
	"context"
	"fmt"
	"strings"
)

// SchemaInfo contains information about a database schema
type SchemaInfo struct {
	Name       string       `json:"name"`
	Tables     []TableInfo  `json:"tables,omitempty"`
}

// TableInfo contains information about a database table
type TableInfo struct {
	SchemaName    string         `json:"schema_name"`
	TableName     string         `json:"table_name"`
	RowCount      int64          `json:"row_count,omitempty"`
	TableSize     string         `json:"table_size,omitempty"`
	Columns       []ColumnInfo   `json:"columns,omitempty"`
	Constraints   []ConstraintInfo `json:"constraints,omitempty"`
	Indexes       []IndexInfo    `json:"indexes,omitempty"`
	PrimaryKeys   []string       `json:"primary_keys,omitempty"`
	ForeignKeys   []ForeignKeyInfo `json:"foreign_keys,omitempty"`
	Triggers      []TriggerInfo  `json:"triggers,omitempty"`
}

// ColumnInfo contains information about a table column
type ColumnInfo struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	IsNullable   bool   `json:"is_nullable"`
	ColumnDefault string `json:"column_default,omitempty"`
	CharacterMaximumLength *int `json:"character_maximum_length,omitempty"`
	NumericPrecision *int  `json:"numeric_precision,omitempty"`
	NumericScale   *int   `json:"numeric_scale,omitempty"`
	OrdinalPosition int   `json:"ordinal_position"`
}

// ConstraintInfo contains information about a table constraint
type ConstraintInfo struct {
	ConstraintName string `json:"constraint_name"`
	ConstraintType string `json:"constraint_type"`
}

// IndexInfo contains information about a table index
type IndexInfo struct {
	IndexName   string   `json:"index_name"`
	IndexType   string   `json:"index_type"`
	IsUnique    bool     `json:"is_unique"`
	IsPrimary   bool     `json:"is_primary"`
	Columns     []string `json:"columns"`
}

// ForeignKeyInfo contains information about a foreign key
type ForeignKeyInfo struct {
	ConstraintName    string `json:"constraint_name"`
	Columns           string `json:"columns"`
	ForeignTableSchema string `json:"foreign_table_schema"`
	ForeignTableName  string `json:"foreign_table_name"`
	ForeignColumns    string `json:"foreign_columns"`
	OnUpdate          string `json:"on_update"`
	OnDelete          string `json:"on_delete"`
}

// TriggerInfo contains information about a trigger
type TriggerInfo struct {
	TriggerName string `json:"trigger_name"`
	ActionTiming string `json:"action_timing"`
	EventManipulation string `json:"event_manipulation"`
	ActionStatement string `json:"action_statement"`
}

// SchemaQuerier provides schema inspection capabilities
type SchemaQuerier struct {
	conn *Connector
}

// NewSchemaQuerier creates a new schema querier
func NewSchemaQuerier(conn *Connector) *SchemaQuerier {
	return &SchemaQuerier{conn: conn}
}

// ListSchemas returns a list of all schemas in the database
func (s *SchemaQuerier) ListSchemas(ctx context.Context) ([]string, error) {
	query := `
		SELECT schema_name
		FROM information_schema.schemata
		WHERE schema_name NOT IN ('pg_catalog', 'information_schema', 'pg_toast')
		ORDER BY schema_name;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list schemas: %w", err)
	}

	schemas := make([]string, 0, len(result.Rows))
	for _, row := range result.Rows {
		if name, ok := row["schema_name"].(string); ok {
			schemas = append(schemas, name)
		}
	}

	return schemas, nil
}

// ListTables returns a list of all tables in the database or a specific schema
func (s *SchemaQuerier) ListTables(ctx context.Context, schemaPattern string) ([]TableInfo, error) {
	// Use a single query to get both table info and row counts
	query := `
		SELECT
			t.schemaname,
			t.tablename,
			'N/A' as table_size,
			COALESCE(c.reltuples::bigint, 0) as row_count
		FROM pg_tables t
		LEFT JOIN pg_class c ON c.relname = t.tablename
		LEFT JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = t.schemaname
	`

	args := []interface{}{}

	if schemaPattern != "" {
		query += " WHERE t.schemaname = $1"
		args = append(args, schemaPattern)
	}

	query += " ORDER BY t.schemaname, t.tablename"

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{Params: args})
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}

	tables := make([]TableInfo, 0, len(result.Rows))
	for _, row := range result.Rows {
		table := TableInfo{
			SchemaName: coalesceString(row["schemaname"]),
			TableName:  coalesceString(row["tablename"]),
			TableSize:  coalesceString(row["table_size"]),
			RowCount:   coalesceInt64(row["row_count"]),
		}
		tables = append(tables, table)
	}

	return tables, nil
}

// DescribeTable returns detailed information about a specific table
func (s *SchemaQuerier) DescribeTable(ctx context.Context, schemaName, tableName string) (*TableInfo, error) {
	if schemaName == "" {
		schemaName = "public"
	}

	tableInfo := &TableInfo{
		SchemaName: schemaName,
		TableName:  tableName,
	}

	// Get basic table info
	tableInfo.RowCount, _ = s.GetTableRowCount(ctx, schemaName, tableName)

	// Get columns
	columns, err := s.GetTableColumns(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.Columns = columns
	}

	// Get constraints
	constraints, err := s.GetTableConstraints(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.Constraints = constraints
	}

	// Get indexes
	indexes, err := s.GetTableIndexes(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.Indexes = indexes
	}

	// Get primary keys
	pkColumns, err := s.GetPrimaryKeyColumns(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.PrimaryKeys = pkColumns
	}

	// Get foreign keys
	foreignKeys, err := s.GetForeignKeys(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.ForeignKeys = foreignKeys
	}

	// Get triggers
	triggers, err := s.GetTriggers(ctx, schemaName, tableName)
	if err == nil {
		tableInfo.Triggers = triggers
	}

	return tableInfo, nil
}

// GetTableColumns returns column information for a table
func (s *SchemaQuerier) GetTableColumns(ctx context.Context, schemaName, tableName string) ([]ColumnInfo, error) {
	query := `
		SELECT
			column_name,
			data_type,
			is_nullable,
			column_default,
			character_maximum_length,
			numeric_precision,
			numeric_scale,
			ordinal_position
		FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY ordinal_position;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get table columns: %w", err)
	}

	columns := make([]ColumnInfo, 0, len(result.Rows))
	for _, row := range result.Rows {
		col := ColumnInfo{
			Name:           coalesceString(row["column_name"]),
			DataType:       coalesceString(row["data_type"]),
			IsNullable:     coalesceString(row["is_nullable"]) == "YES",
			ColumnDefault:  coalesceString(row["column_default"]),
			OrdinalPosition: int(coalesceInt64(row["ordinal_position"])),
		}

		if v, ok := row["character_maximum_length"].(int64); ok && v > 0 {
			casted := int(v)
			col.CharacterMaximumLength = &casted
		}
		if v, ok := row["numeric_precision"].(int64); ok && v > 0 {
			casted := int(v)
			col.NumericPrecision = &casted
		}
		if v, ok := row["numeric_scale"].(int64); ok && v > 0 {
			casted := int(v)
			col.NumericScale = &casted
		}

		columns = append(columns, col)
	}

	return columns, nil
}

// GetTableConstraints returns constraint information for a table
func (s *SchemaQuerier) GetTableConstraints(ctx context.Context, schemaName, tableName string) ([]ConstraintInfo, error) {
	query := `
		SELECT
			constraint_name,
			constraint_type
		FROM information_schema.table_constraints
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY constraint_type, constraint_name;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get table constraints: %w", err)
	}

	constraints := make([]ConstraintInfo, 0, len(result.Rows))
	for _, row := range result.Rows {
		constraint := ConstraintInfo{
			ConstraintName: coalesceString(row["constraint_name"]),
			ConstraintType: coalesceString(row["constraint_type"]),
		}
		constraints = append(constraints, constraint)
	}

	return constraints, nil
}

// GetTableIndexes returns index information for a table
func (s *SchemaQuerier) GetTableIndexes(ctx context.Context, schemaName, tableName string) ([]IndexInfo, error) {
	query := `
		SELECT
			i.indexname,
			i.indexdef,
			i.indisunique,
			i.indisprimary,
			COALESCE(a.attname, '') as column_name
		FROM pg_indexes i
		JOIN pg_class t ON t.relname = i.tablename
		JOIN pg_index ix ON ix.indexrelid = (
			SELECT oid FROM pg_class WHERE relname = i.indexname
		)
		LEFT JOIN pg_attribute a ON a.attrelid = t.oid
			AND a.attnum = ANY(ix.indkey)
			AND a.attnum > 0
		WHERE i.schemaname = $1 AND i.tablename = $2
		ORDER BY i.indexname, a.attnum;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get table indexes: %w", err)
	}

	// Group by index
	indexMap := make(map[string]*IndexInfo)
	for _, row := range result.Rows {
		indexName := coalesceString(row["indexname"])
		columnName := coalesceString(row["column_name"])

		if _, exists := indexMap[indexName]; !exists {
			// Parse index type from indexdef
			indexDef := coalesceString(row["indexdef"])
			indexType := "btree"
			if strings.Contains(strings.ToLower(indexDef), "using gin") {
				indexType = "gin"
			} else if strings.Contains(strings.ToLower(indexDef), "using gist") {
				indexType = "gist"
			} else if strings.Contains(strings.ToLower(indexDef), "using hash") {
				indexType = "hash"
			}

			indexMap[indexName] = &IndexInfo{
				IndexName: indexName,
				IndexType: indexType,
				IsUnique:  coalesceBool(row["indisunique"]),
				IsPrimary: coalesceBool(row["indisprimary"]),
				Columns:   []string{},
			}
		}

		if columnName != "" {
			indexMap[indexName].Columns = append(indexMap[indexName].Columns, columnName)
		}
	}

	indexes := make([]IndexInfo, 0, len(indexMap))
	for _, index := range indexMap {
		indexes = append(indexes, *index)
	}

	return indexes, nil
}

// GetPrimaryKeyColumns returns the primary key column names for a table
func (s *SchemaQuerier) GetPrimaryKeyColumns(ctx context.Context, schemaName, tableName string) ([]string, error) {
	query := `
		SELECT
			a.attname as column_name
		FROM pg_index i
		JOIN pg_class t ON t.oid = i.indrelid
		JOIN pg_class c ON c.oid = i.indexrelid
		JOIN pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = ANY(i.indkey)
		WHERE n.nspname = $1 AND t.relname = $2 AND i.indisprimary = true
		ORDER BY a.attnum;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get primary key columns: %w", err)
	}

	columns := make([]string, 0, len(result.Rows))
	for _, row := range result.Rows {
		columns = append(columns, coalesceString(row["column_name"]))
	}

	return columns, nil
}

// GetForeignKeys returns foreign key information for a table
func (s *SchemaQuerier) GetForeignKeys(ctx context.Context, schemaName, tableName string) ([]ForeignKeyInfo, error) {
	query := `
		SELECT
			conname,
			ARRAY_AGG(a1.attname ORDER BY k.n) AS columns,
			c2.nspname AS foreign_table_schema,
			c3.relname AS foreign_table_name,
			ARRAY_AGG(a2.attname ORDER BY k.n) AS foreign_columns,
			confupdtype,
			confdeltype
		FROM (
			SELECT
				con.oid,
				con.conname,
				con.confrelid,
				con.conrelid,
				generate_subscripts(con.conkey, 1) AS n,
				UNNEST(con.conkey) AS conkey,
				UNNEST(con.confkey) AS confkey
			FROM pg_constraint con
			JOIN pg_namespace n ON n.oid = con.connamespace
			JOIN pg_class c ON c.oid = con.conrelid
			WHERE n.nspname = $1 AND c.relname = $2 AND contype = 'f'
		) k
		JOIN pg_class c1 ON c1.oid = k.conrelid
		JOIN pg_class c3 ON c3.oid = k.confrelid
		JOIN pg_namespace c2 ON c2.oid = c3.relnamespace
		JOIN pg_attribute a1 ON a1.attrelid = k.conrelid AND a1.attnum = k.conkey
		JOIN pg_attribute a2 ON a2.attrelid = k.confrelid AND a2.attnum = k.confkey
		GROUP BY con.oid, conname, c2.nspname, c3.relname, confupdtype, confdeltype
		ORDER BY conname;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}

	foreignKeys := make([]ForeignKeyInfo, 0, len(result.Rows))
	for _, row := range result.Rows {
		fk := ForeignKeyInfo{
			ConstraintName:     coalesceString(row["conname"]),
			Columns:            arrayToString(row["columns"]),
			ForeignTableSchema: coalesceString(row["foreign_table_schema"]),
			ForeignTableName:  coalesceString(row["foreign_table_name"]),
			ForeignColumns:    arrayToString(row["foreign_columns"]),
			OnUpdate:          decodeFKAction(coalesceString(row["confupdtype"])),
			OnDelete:          decodeFKAction(coalesceString(row["confdeltype"])),
		}
		foreignKeys = append(foreignKeys, fk)
	}

	return foreignKeys, nil
}

// GetTriggers returns trigger information for a table
func (s *SchemaQuerier) GetTriggers(ctx context.Context, schemaName, tableName string) ([]TriggerInfo, error) {
	query := `
		SELECT
			t.tgname AS trigger_name,
			p.proname AS procedure_name,
			t.tgtype::integer & 66 != 0 AS is_row_trigger,
			t.tgtype::integer & 64 != 0 AS is_before,
			t.tgtype::integer & 28 != 0 AS event_type
		FROM pg_trigger t
		JOIN pg_class c ON c.oid = t.tgrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_proc p ON p.oid = t.tgfoid
		WHERE n.nspname = $1 AND c.relname = $2
		AND NOT t.tgisinternal
		ORDER BY t.tgname;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get triggers: %w", err)
	}

	triggers := make([]TriggerInfo, 0, len(result.Rows))
	for _, row := range result.Rows {
		eventType := int(coalesceInt64(row["event_type"]))
		trigger := TriggerInfo{
			TriggerName: coalesceString(row["trigger_name"]),
			ActionTiming: getTiming(row),
			EventManipulation: getEventType(eventType),
			ActionStatement: coalesceString(row["procedure_name"]) + "()",
		}
		triggers = append(triggers, trigger)
	}

	return triggers, nil
}

// GetTableRowCount returns the approximate row count for a table
func (s *SchemaQuerier) GetTableRowCount(ctx context.Context, schemaName, tableName string) (int64, error) {
	query := `
		SELECT reltuples::bigint AS row_count
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relname = $2;
	`

	result, err := s.conn.ExecuteQuery(ctx, query, QueryOptions{
		Params: []interface{}{schemaName, tableName},
	})
	if err != nil {
		return 0, fmt.Errorf("failed to get table row count: %w", err)
	}

	if len(result.Rows) == 0 {
		return 0, nil
	}

	return coalesceInt64(result.Rows[0]["row_count"]), nil
}

// GetFullSchema returns complete schema information for the database
func (s *SchemaQuerier) GetFullSchema(ctx context.Context) (map[string]SchemaInfo, error) {
	schemas, err := s.ListSchemas(ctx)
	if err != nil {
		return nil, err
	}

	schemaMap := make(map[string]SchemaInfo)
	for _, schemaName := range schemas {
		tables, err := s.ListTables(ctx, schemaName)
		if err != nil {
			// Continue even if we can't get tables for a schema
			continue
		}

		schemaMap[schemaName] = SchemaInfo{
			Name:   schemaName,
			Tables: tables,
		}
	}

	return schemaMap, nil
}

// Helper functions
func coalesceString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func coalesceInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	if i, ok := v.(int64); ok {
		return i
	}
	if i, ok := v.(int); ok {
		return int64(i)
	}
	return 0
}

func coalesceBool(v interface{}) bool {
	if v == nil {
		return false
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func arrayToString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func decodeFKAction(action string) string {
	switch action {
	case "a":
		return "NO ACTION"
	case "r":
		return "RESTRICT"
	case "c":
		return "CASCADE"
	case "n":
		return "SET NULL"
	case "d":
		return "SET DEFAULT"
	default:
		return "UNKNOWN"
	}
}

func getTiming(row map[string]interface{}) string {
	if coalesceBool(row["is_before"]) {
		return "BEFORE"
	}
	return "AFTER"
}

func getEventType(eventType int) string {
	// Bit flags: 1=INSERT, 2=DELETE, 4=UPDATE
	types := []string{}
	if eventType&1 != 0 {
		types = append(types, "INSERT")
	}
	if eventType&2 != 0 {
		types = append(types, "DELETE")
	}
	if eventType&4 != 0 {
		types = append(types, "UPDATE")
	}
	if eventType&8 != 0 {
		types = append(types, "TRUNCATE")
	}
	if len(types) == 0 {
		return "UNKNOWN"
	}
	return strings.Join(types, " OR ")
}

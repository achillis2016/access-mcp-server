package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"github.com/mark3labs/mcp-go/mcp"
)

// --- discover_database ---
func discoverDatabaseHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	tables, err := getTables(conn)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取表列表失败: %v", err)), nil
	}

	var summary strings.Builder
	fmt.Fprintf(&summary, "数据库: %s\n", dbPath)
	fmt.Fprintf(&summary, "表数量: %d\n\n", len(tables))

	for _, table := range tables {
		countSQL := fmt.Sprintf("SELECT COUNT(*) as cnt FROM %s", quoteTableName(table))
		cnt, _ := querySingleValue(conn, countSQL)

		_, _, colCount, _ := getColumns(conn, table)

		fmt.Fprintf(&summary, "- %s (%d列, 约%v行)\n", table, colCount, cnt)
	}

	return mcp.NewToolResultText(summary.String()), nil
}

// --- get_schema_summary ---
func getSchemaSummaryHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	tables, err := getTables(conn)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取表列表失败: %v", err)), nil
	}

	var summary strings.Builder
	fmt.Fprintf(&summary, "数据库概要 (%d个表):\n\n", len(tables))

	for _, table := range tables {
		countSQL := fmt.Sprintf("SELECT COUNT(*) as cnt FROM %s", quoteTableName(table))
		cnt, _ := querySingleValue(conn, countSQL)

		_, _, colCount, _ := getColumns(conn, table)

		fmt.Fprintf(&summary, "%s: %d列, %v行\n", table, colCount, cnt)
	}

	return mcp.NewToolResultText(summary.String()), nil
}

// --- explain_table ---
func explainTableHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if err := validateTable(conn, tableName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var result strings.Builder

	names, types, colCount, _ := getColumns(conn, tableName)

	fmt.Fprintf(&result, "表: %s\n\n列信息:\n", tableName)
	for i := 0; i < colCount; i++ {
		fmt.Fprintf(&result, "  - %s (类型:%s)\n", names[i], types[i])
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) as cnt FROM %s", quoteTableName(tableName))
	cnt, _ := querySingleValue(conn, countSQL)
	fmt.Fprintf(&result, "\n行数: %v\n", cnt)

	sampleSQL := fmt.Sprintf("SELECT TOP 5 * FROM %s", quoteTableName(tableName))
	samples, _, _ := queryToMaps(conn, sampleSQL)
	if len(samples) > 0 {
		result.WriteString("\n示例数据:\n")
		for i, row := range samples {
			fmt.Fprintf(&result, "  行%d: %v\n", i+1, row)
		}
	}

	result.WriteString("\n示例查询:\n")
	fmt.Fprintf(&result, "  SELECT * FROM [%s]\n", tableName)
	fmt.Fprintf(&result, "  SELECT TOP 10 * FROM [%s]\n", tableName)

	return mcp.NewToolResultText(result.String()), nil
}

// --- show_table ---
func showTableHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if err := validateTable(conn, tableName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	names, types, colCount, _ := getColumns(conn, tableName)

	var result strings.Builder
	fmt.Fprintf(&result, "表: %s\n列: %d\n\n", tableName, colCount)
	result.WriteString("列名:\n")
	for i := 0; i < colCount; i++ {
		fmt.Fprintf(&result, "  %d. %s (类型:%s)\n", i+1, names[i], types[i])
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) as cnt FROM %s", quoteTableName(tableName))
	cnt, _ := querySingleValue(conn, countSQL)
	fmt.Fprintf(&result, "\n总行数: %v\n", cnt)

	sampleSQL := fmt.Sprintf("SELECT TOP 5 * FROM %s", quoteTableName(tableName))
	samples, _, _ := queryToMaps(conn, sampleSQL)
	if len(samples) > 0 {
		result.WriteString("\n示例数据(前5行):\n")
		result.WriteString(strings.Join(names, " | "))
		result.WriteString("\n")
		result.WriteString(strings.Repeat("-", 80))
		result.WriteString("\n")
		for _, row := range samples {
			var vals []string
			for _, col := range names {
				vals = append(vals, fmt.Sprintf("%v", row[col]))
			}
			result.WriteString(strings.Join(vals, " | "))
			result.WriteString("\n")
		}
	}

	return mcp.NewToolResultText(result.String()), nil
}

// --- list_tables ---
func listTablesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	tables, err := getTables(conn)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取表列表失败: %v", err)), nil
	}

	return mcp.NewToolResultText(strings.Join(tables, "\n")), nil
}

// --- query_database ---
func queryDatabaseHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sql, err := request.RequireString("sql")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	results, columns, err := queryToMaps(conn, sql)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if !isSelectQuery(sql) {
		return mcp.NewToolResultText(fmt.Sprintf("执行成功，影响%d行", len(results))), nil
	}

	var result strings.Builder
	result.WriteString(formatTableOutput(results, columns))
	fmt.Fprintf(&result, "共%d行", len(results))

	return mcp.NewToolResultText(result.String()), nil
}

// --- smart_query ---
func smartQueryHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	question, err := request.RequireString("question")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	tables, err := getTables(conn)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取表列表失败: %v", err)), nil
	}

	questionLower := strings.ToLower(question)
	var matchedTable string
	for _, table := range tables {
		if strings.Contains(questionLower, strings.ToLower(table)) {
			matchedTable = table
			break
		}
	}

	if matchedTable == "" && len(tables) > 0 {
		matchedTable = tables[0]
	}

	if matchedTable == "" {
		return mcp.NewToolResultError("无法匹配到任何表。可用表: " + strings.Join(tables, ", ")), nil
	}

	sql := fmt.Sprintf("SELECT TOP 20 * FROM %s", quoteTableName(matchedTable))

	results, columns, err := queryToMaps(conn, sql)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("查询失败: %v", err)), nil
	}

	var result strings.Builder
	fmt.Fprintf(&result, "问题: %s\n", question)
	fmt.Fprintf(&result, "使用表: %s\n\n", matchedTable)
	fmt.Fprintf(&result, "SQL: %s\n\n", sql)
	result.WriteString(formatTableOutput(results, columns))
	fmt.Fprintf(&result, "共%d行", len(results))

	return mcp.NewToolResultText(result.String()), nil
}

// --- get_database_info ---
func getDatabaseInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	info, err := os.Stat(dbPath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("获取文件信息失败: %v", err)), nil
	}

	tables, _ := getTables(conn)

	var result strings.Builder
	fmt.Fprintf(&result, "数据库: %s\n", dbPath)
	fmt.Fprintf(&result, "文件大小: %d 字节 (%.2f MB)\n", info.Size(), float64(info.Size())/(1024*1024))
	fmt.Fprintf(&result, "修改时间: %s\n", info.ModTime())
	fmt.Fprintf(&result, "表数量: %d\n", len(tables))
	fmt.Fprintf(&result, "表列表: %s\n", strings.Join(tables, ", "))

	return mcp.NewToolResultText(result.String()), nil
}

// --- backup_database ---
func backupDatabaseHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	backupPath, err := request.RequireString("backup_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	sourceData, err := os.ReadFile(dbPath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("读取源文件失败: %v", err)), nil
	}

	backupDir := filepath.Dir(backupPath)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("创建备份目录失败: %v", err)), nil
	}

	if err := os.WriteFile(backupPath, sourceData, 0644); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("写入备份文件失败: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("备份成功: %s -> %s", dbPath, backupPath)), nil
}

// --- list_columns ---
func listColumnsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if err := validateTable(conn, tableName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	rs, err := oleutil.CallMethod(conn, "Execute", fmt.Sprintf("SELECT TOP 1 * FROM %s", quoteTableName(tableName)))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("查询失败: %v", err)), nil
	}
	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	fieldsObj, _ := oleutil.GetProperty(rsDisp, "Fields")
	fieldsDisp := fieldsObj.ToIDispatch()
	defer fieldsDisp.Release()

	countVal, _ := oleutil.GetProperty(fieldsDisp, "Count")
	colCount := int(countVal.Val)

	var result strings.Builder
	fmt.Fprintf(&result, "表 '%s' 的列信息:\n\n", tableName)

	for i := 0; i < colCount; i++ {
		idx := ole.NewVariant(ole.VT_I4, int64(i))
		fieldVal, _ := oleutil.CallMethod(fieldsDisp, "Item", idx)
		idx.Clear()
		if fieldVal != nil {
			fieldDisp := fieldVal.ToIDispatch()
			if fieldDisp != nil {
				nameVal, _ := oleutil.GetProperty(fieldDisp, "Name")
				typeVal, _ := oleutil.GetProperty(fieldDisp, "Type")
				definedSizeVal, _ := oleutil.GetProperty(fieldDisp, "DefinedSize")
				fmt.Fprintf(&result, "列%d: %s\n", i+1, nameVal.ToString())
				fmt.Fprintf(&result, "  类型: %v\n", typeVal.Val)
				fmt.Fprintf(&result, "  大小: %v\n", definedSizeVal.Val)
				fieldDisp.Release()
			}
		}
	}

	return mcp.NewToolResultText(result.String()), nil
}

// --- get_table_info ---
func getTableInfoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if err := validateTable(conn, tableName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) as cnt FROM %s", quoteTableName(tableName))
	cnt, _ := querySingleValue(conn, countSQL)

	names, types, colCount, _ := getColumns(conn, tableName)

	var columns []string
	for i := 0; i < colCount; i++ {
		columns = append(columns, fmt.Sprintf("%s(%s)", names[i], types[i]))
	}

	var result strings.Builder
	fmt.Fprintf(&result, "表: %s\n", tableName)
	fmt.Fprintf(&result, "行数: %v\n", cnt)
	fmt.Fprintf(&result, "列数: %d\n", colCount)
	fmt.Fprintf(&result, "列: %s\n\n", strings.Join(columns, ", "))

	sampleSQL := fmt.Sprintf("SELECT TOP 5 * FROM %s", quoteTableName(tableName))
	samples, _, _ := queryToMaps(conn, sampleSQL)
	if len(samples) > 0 {
		result.WriteString("示例数据:\n")
		for _, row := range samples {
			fmt.Fprintf(&result, "  行: %v\n", row)
		}
	}

	return mcp.NewToolResultText(result.String()), nil
}

// --- list_indexes ---
func listIndexesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	tableName := request.GetString("table_name", "")

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if tableName != "" {
		if err := validateTable(conn, tableName); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var result strings.Builder
		fmt.Fprintf(&result, "表 '%s' 的索引:\n\n", tableName)

		idxSQL := fmt.Sprintf(`
			SELECT MSysIndexes.Name, MSysIndexes.TableName, MSysIndexes.Flags
			FROM MSysIndexes
			WHERE MSysIndexes.TableName = '%s'
			ORDER BY MSysIndexes.Name`, tableName)

		results, _, err := queryToMaps(conn, idxSQL)
		if err != nil {
			result.WriteString("注: Access数据库索引信息需要通过ADOX获取，当前显示基本信息。\n")
		} else {
			for _, row := range results {
				fmt.Fprintf(&result, "- %v (表: %v, 标志: %v)\n",
					row["Name"], row["TableName"], row["Flags"])
			}
		}

		return mcp.NewToolResultText(result.String()), nil
	}

	tables, _ := getTables(conn)
	var result strings.Builder
	fmt.Fprintf(&result, "数据库索引概览 (%d个表):\n\n", len(tables))
	for _, t := range tables {
		fmt.Fprintf(&result, "表: %s - 使用 list_indexes 并指定table_name查看详情\n", t)
	}

	return mcp.NewToolResultText(result.String()), nil
}

// --- execute_sql ---
func executeSQLHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sqlQuery, err := request.RequireString("sql_query")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if isSelectQuery(sqlQuery) {
		results, columns, err := queryToMaps(conn, sqlQuery)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		var result strings.Builder
		result.WriteString(formatTableOutput(results, columns))
		fmt.Fprintf(&result, "共%d行", len(results))

		return mcp.NewToolResultText(result.String()), nil
	}

	affected, err := executeNonQuery(conn, sqlQuery)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("执行成功，影响%d行", affected)), nil
}

// --- export_data ---
func exportDataHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	format := request.GetString("format", "csv")
	outputPath := request.GetString("output_path", "")
	limit := request.GetInt("limit", 0)

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if err := validateTable(conn, tableName); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var sql string
	if limit > 0 {
		sql = fmt.Sprintf("SELECT TOP %d * FROM %s", limit, quoteTableName(tableName))
	} else {
		sql = fmt.Sprintf("SELECT * FROM %s", quoteTableName(tableName))
	}

	results, columns, err := queryToMaps(conn, sql)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var output string
	if format == "json" {
		jsonData, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("JSON序列化失败: %v", err)), nil
		}
		output = string(jsonData)
	} else {
		var buf strings.Builder
		writer := csv.NewWriter(&buf)
		writer.Write(columns)
		for _, row := range results {
			var record []string
			for _, col := range columns {
				record = append(record, fmt.Sprintf("%v", row[col]))
			}
			writer.Write(record)
		}
		writer.Flush()
		output = buf.String()
	}

	if outputPath != "" {
		dir := filepath.Dir(outputPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("创建目录失败: %v", err)), nil
		}
		if err := os.WriteFile(outputPath, []byte(output), 0644); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("写入文件失败: %v", err)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("导出成功: %s (%d行)", outputPath, len(results))), nil
	}

	return mcp.NewToolResultText(output), nil
}

// --- import_data ---
func importDataHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	tableName, err := request.RequireString("table_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	filePath, err := request.RequireString("file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	format := request.GetString("format", "csv")

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("解析文件路径失败: %v", err)), nil
	}

	data, err := os.ReadFile(absFilePath)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("读取文件失败: %v", err)), nil
	}

	var records []map[string]string

	if format == "json" {
		var jsonRecords []map[string]any
		if err := json.Unmarshal(data, &jsonRecords); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("JSON解析失败: %v", err)), nil
		}
		for _, record := range jsonRecords {
			strRecord := make(map[string]string)
			for k, v := range record {
				strRecord[k] = fmt.Sprintf("%v", v)
			}
			records = append(records, strRecord)
		}
	} else {
		reader := csv.NewReader(strings.NewReader(string(data)))
		headers, err := reader.Read()
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("CSV读取失败: %v", err)), nil
		}
		for {
			row, err := reader.Read()
			if err != nil {
				break
			}
			record := make(map[string]string)
			for i, h := range headers {
				if i < len(row) {
					record[h] = row[i]
				}
			}
			records = append(records, record)
		}
	}

	if len(records) == 0 {
		return mcp.NewToolResultError("文件中没有数据"), nil
	}

	var inserted int
	for _, record := range records {
		var cols []string
		var vals []string
		for k, v := range record {
			cols = append(cols, quoteTableName(k))
			vals = append(vals, "'"+strings.ReplaceAll(v, "'", "''")+"'")
		}
		sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
			quoteTableName(tableName),
			strings.Join(cols, ", "),
			strings.Join(vals, ", "))

		_, err := executeNonQuery(conn, sql)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("插入数据失败: %v\nSQL: %s", err, sql)), nil
		}
		inserted++
	}

	return mcp.NewToolResultText(fmt.Sprintf("导入成功: %d行插入到表'%s'", inserted, tableName)), nil
}

// --- get_query_plan ---
func getQueryPlanHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sqlQuery, err := request.RequireString("sql_query")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	dbPath, err := request.RequireString("db_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	conn, err := openDB(dbPath)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	defer closeDB(conn)

	if !isSelectQuery(sqlQuery) {
		return mcp.NewToolResultError("仅支持SELECT查询的查询计划分析"), nil
	}

	results, columns, err := queryToMaps(conn, sqlQuery)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("查询执行失败: %v", err)), nil
	}

	var result strings.Builder
	fmt.Fprintf(&result, "查询: %s\n\n", sqlQuery)
	fmt.Fprintf(&result, "结果列: %s\n", strings.Join(columns, ", "))
	fmt.Fprintf(&result, "返回行数: %d\n", len(results))
	result.WriteString("\n注: Access数据库不支持EXPLAIN QUERY PLAN命令，以上为查询执行结果信息。")

	return mcp.NewToolResultText(result.String()), nil
}

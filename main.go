package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "doctor":
			os.Exit(RunDoctor())
		case "conn":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "用法: access-mcp-server conn <db_path>")
				os.Exit(1)
			}
			os.Exit(RunConn(os.Args[2]))
		case "query":
			if len(os.Args) < 4 {
				fmt.Fprintln(os.Stderr, "用法: access-mcp-server query <db_path> <sql>")
				os.Exit(1)
			}
			os.Exit(RunQuery(os.Args[2], os.Args[3]))
		}
	}

	s := server.NewMCPServer(
		"access-mcp-server",
		"1.0.0",
		server.WithToolCapabilities(false),
	)

	// 发现与查询工具
	s.AddTool(discoverDatabaseTool, discoverDatabaseHandler)
	s.AddTool(getSchemaSummaryTool, getSchemaSummaryHandler)
	s.AddTool(explainTableTool, explainTableHandler)
	s.AddTool(showTableTool, showTableHandler)
	s.AddTool(listTablesTool, listTablesHandler)
	s.AddTool(queryDatabaseTool, queryDatabaseHandler)
	s.AddTool(smartQueryTool, smartQueryHandler)

	// 数据库管理工具
	s.AddTool(getDatabaseInfoTool, getDatabaseInfoHandler)
	s.AddTool(backupDatabaseTool, backupDatabaseHandler)

	// 高级 schema 探索工具
	s.AddTool(listColumnsTool, listColumnsHandler)
	s.AddTool(getTableInfoTool, getTableInfoHandler)
	s.AddTool(listIndexesTool, listIndexesHandler)

	// 数据操作工具
	s.AddTool(executeSQLTool, executeSQLHandler)
	s.AddTool(exportDataTool, exportDataHandler)
	s.AddTool(importDataTool, importDataHandler)

	// 查询分析工具
	s.AddTool(getQueryPlanTool, getQueryPlanHandler)

	if err := server.ServeStdio(s); err != nil {
		println("Server error: " + err.Error())
	}
}

// ==================== 工具定义 ====================

var (
	discoverDatabaseTool = mcp.NewTool("discover_database",
		mcp.WithDescription("获取数据库完整概览：所有表、列、行数"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	getSchemaSummaryTool = mcp.NewTool("get_schema_summary",
		mcp.WithDescription("获取数据库概要：所有表名、行数、列数"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	explainTableTool = mcp.NewTool("explain_table",
		mcp.WithDescription("获取表的详细解释：列类型、示例数据、关系"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	showTableTool = mcp.NewTool("show_table",
		mcp.WithDescription("显示表结构和5行示例数据"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	listTablesTool = mcp.NewTool("list_tables",
		mcp.WithDescription("列出数据库中所有表"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	queryDatabaseTool = mcp.NewTool("query_database",
		mcp.WithDescription("执行SQL查询"),
		mcp.WithString("sql",
			mcp.Required(),
			mcp.Description("SQL查询语句"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	smartQueryTool = mcp.NewTool("smart_query",
		mcp.WithDescription("用自然语言提问，自动构建查询"),
		mcp.WithString("question",
			mcp.Required(),
			mcp.Description("自然语言问题"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	getDatabaseInfoTool = mcp.NewTool("get_database_info",
		mcp.WithDescription("获取数据库文件信息"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	backupDatabaseTool = mcp.NewTool("backup_database",
		mcp.WithDescription("备份数据库到指定路径"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("源数据库路径"),
		),
		mcp.WithString("backup_path",
			mcp.Required(),
			mcp.Description("备份文件路径"),
		),
	)

	listColumnsTool = mcp.NewTool("list_columns",
		mcp.WithDescription("列出表的所有列信息"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	getTableInfoTool = mcp.NewTool("get_table_info",
		mcp.WithDescription("获取表的详细信息：行数、列、示例数据"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	listIndexesTool = mcp.NewTool("list_indexes",
		mcp.WithDescription("列出数据库或指定表的索引"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
		mcp.WithString("table_name",
			mcp.Description("可选，指定表名"),
		),
	)

	executeSQLTool = mcp.NewTool("execute_sql",
		mcp.WithDescription("执行任意SQL语句"),
		mcp.WithString("sql_query",
			mcp.Required(),
			mcp.Description("SQL语句"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
	)

	exportDataTool = mcp.NewTool("export_data",
		mcp.WithDescription("导出表数据为CSV或JSON"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
		mcp.WithString("format",
			mcp.Description("导出格式：csv或json"),
			mcp.Enum("csv", "json"),
		),
		mcp.WithString("output_path",
			mcp.Description("输出文件路径，为空则返回字符串"),
		),
		mcp.WithNumber("limit",
			mcp.Description("限制导出行数"),
		),
	)

	importDataTool = mcp.NewTool("import_data",
		mcp.WithDescription("从CSV或JSON导入数据到表"),
		mcp.WithString("table_name",
			mcp.Required(),
			mcp.Description("目标表名"),
		),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
		mcp.WithString("file_path",
			mcp.Required(),
			mcp.Description("数据文件路径"),
		),
		mcp.WithString("format",
			mcp.Description("文件格式：csv或json"),
			mcp.Enum("csv", "json"),
		),
	)

	getQueryPlanTool = mcp.NewTool("get_query_plan",
		mcp.WithDescription("分析SQL查询计划"),
		mcp.WithString("db_path",
			mcp.Required(),
			mcp.Description("Access数据库文件路径"),
		),
		mcp.WithString("sql_query",
			mcp.Required(),
			mcp.Description("SQL查询语句"),
		),
	)
)

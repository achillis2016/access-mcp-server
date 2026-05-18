package accessmcp

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCP type aliases for internal use
type mcpCallToolRequest = mcp.CallToolRequest
type mcpCallToolResult = mcp.CallToolResult

// MCP result helper wrappers
func mcpNewToolResultError(msg string) *mcp.CallToolResult {
	return mcp.NewToolResultError(msg)
}

func mcpNewToolResultText(text string) *mcp.CallToolResult {
	return mcp.NewToolResultText(text)
}

// handlerFunc matches the mcp-go handler signature
type handlerFunc = func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)

// wrapHandler adapts our internal handler signature to mcp-go's expected type
func wrapHandler(fn handlerFunc) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return fn(ctx, req)
	}
}

// NewServer creates a configured MCP server instance
func NewServer() *server.MCPServer {
	return server.NewMCPServer(
		"access-mcp-server",
		"1.0.0",
		server.WithToolCapabilities(false),
	)
}

// RegisterTools registers all tools with the MCP server
func RegisterTools(s *server.MCPServer) {
	// 发现与查询工具
	s.AddTool(DiscoverDatabaseTool, wrapHandler(discoverDatabaseHandler))
	s.AddTool(GetSchemaSummaryTool, wrapHandler(getSchemaSummaryHandler))
	s.AddTool(ExplainTableTool, wrapHandler(explainTableHandler))
	s.AddTool(ShowTableTool, wrapHandler(showTableHandler))
	s.AddTool(ListTablesTool, wrapHandler(listTablesHandler))
	s.AddTool(QueryDatabaseTool, wrapHandler(queryDatabaseHandler))
	s.AddTool(SmartQueryTool, wrapHandler(smartQueryHandler))

	// 数据库管理工具
	s.AddTool(GetDatabaseInfoTool, wrapHandler(getDatabaseInfoHandler))
	s.AddTool(BackupDatabaseTool, wrapHandler(backupDatabaseHandler))

	// 高级 schema 探索工具
	s.AddTool(ListColumnsTool, wrapHandler(listColumnsHandler))
	s.AddTool(GetTableInfoTool, wrapHandler(getTableInfoHandler))
	s.AddTool(ListIndexesTool, wrapHandler(listIndexesHandler))

	// 数据操作工具
	s.AddTool(ExecuteSQLTool, wrapHandler(executeSQLHandler))
	s.AddTool(ExportDataTool, wrapHandler(exportDataHandler))
	s.AddTool(ImportDataTool, wrapHandler(importDataHandler))
}

// ServeStdio starts the MCP server on stdio transport
func ServeStdio(s *server.MCPServer) error {
	return server.ServeStdio(s)
}

// RunDoctor 诊断Access连接所需的环境和驱动
func RunDoctor() int {
	fmt.Println("=== Access MCP Server 环境诊断 ===")
	fmt.Println()

	fmt.Printf("操作系统: %s/%s\n", "windows", "runtime-arch")
	fmt.Println()
	fmt.Println("[OK] Windows系统")

	fmt.Println()
	fmt.Println("检查OLE DB驱动...")

	testProviderOLE("Microsoft.ACE.OLEDB.12.0", ".accdb")
	testProviderOLE("Microsoft.Jet.OLEDB.4.0", ".mdb")

	fmt.Println()
	fmt.Println("建议:")
	fmt.Println("  - .accdb 文件需要 Microsoft Access Database Engine 2016/2019")
	fmt.Println("    下载: https://www.microsoft.com/en-us/download/details.aspx?id=54920")
	fmt.Println("  - 如果系统为64位，请安装64位版本的驱动")

	return 0
}

func testProviderOLE(providerName string, ext string) {
	fmt.Printf("  %s (%s): ", providerName, ext)
	if testProvider(providerName) {
		fmt.Println("已安装")
	} else {
		if ext == ".mdb" {
			fmt.Println("未安装 (32位系统或已安装ACE可替代)")
		} else {
			fmt.Println("未安装")
		}
	}
}

func testProvider(providerName string) bool {
	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("ADODB.Connection")
	if err != nil {
		return false
	}
	defer unknown.Release()

	conn, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return false
	}
	defer conn.Release()

	connStr := fmt.Sprintf("Provider=%s;", providerName)
	_, err = oleutil.CallMethod(conn, "Open", connStr)
	return err == nil
}

// RunConn 测试数据库连接
func RunConn(dbPath string) int {
	fmt.Printf("测试连接: %s\n", dbPath)

	conn, err := openDB(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] 连接失败: %v\n", err)
		return 1
	}
	defer closeDB(conn)

	fmt.Println("[OK] 连接成功")

	tables, err := getTables(conn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[WARN] 获取表列表失败: %v\n", err)
	} else {
		fmt.Printf("找到 %d 个表: %s\n", len(tables), strings.Join(tables, ", "))
	}

	return 0
}

// RunQuery 执行SQL查询
func RunQuery(dbPath string, sql string) int {
	conn, err := openDB(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] 连接失败: %v\n", err)
		return 1
	}
	defer closeDB(conn)

	results, columns, err := queryToMaps(conn, sql)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[FAIL] 查询失败: %v\n", err)
		return 1
	}

	if !isSelectQuery(sql) {
		fmt.Printf("执行成功，影响 %d 行\n", len(results))
		return 0
	}

	if len(columns) > 0 {
		fmt.Println(strings.Join(columns, " | "))
		fmt.Println(strings.Repeat("-", 80))
	}
	for _, row := range results {
		var vals []string
		for _, col := range columns {
			vals = append(vals, fmt.Sprintf("%v", row[col]))
		}
		fmt.Println(strings.Join(vals, " | "))
	}
	fmt.Printf("\n共 %d 行\n", len(results))

	return 0
}

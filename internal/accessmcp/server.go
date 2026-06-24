package accessmcp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"golang.org/x/sys/windows/registry"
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
func RunDoctor(showAll bool) int {
	fmt.Println("=== Access MCP Server 环境诊断 ===")
	fmt.Println()

	fmt.Printf("操作系统: %s\n", runtime.GOOS)
	fmt.Printf("当前程序架构: %s\n", programArchLabel(runtime.GOARCH))
	if runtime.GOOS != "windows" {
		fmt.Println("[FAIL] 非 Windows 系统，当前程序仅支持 Windows")
		return 1
	}
	fmt.Println()
	fmt.Println("[OK] Windows系统")
	if showAll {
		fmt.Println("检测模式: all (输出全部探测细节)")
	} else {
		fmt.Println("检测模式: default (仅当前架构推荐项)")
		fmt.Println("提示: 使用 doctor all 可查看完整探测信息")
	}

	fmt.Println()
	fmt.Println("检查OLE DB驱动...")

	aceInstalled, aceDetail := probeProvider("Microsoft.ACE.OLEDB.12.0", ".accdb")
	if aceInstalled {
		fmt.Println("  [OK] Microsoft.ACE.OLEDB.12.0 (.accdb/.mdb): 可用")
	} else {
		fmt.Println("  [FAIL] Microsoft.ACE.OLEDB.12.0 (.accdb/.mdb): 未检测到")
	}
	if showAll && aceDetail != "" {
		fmt.Printf("         细节: %s\n", aceDetail)
	}

	if runtime.GOARCH == "386" || showAll {
		jetInstalled, jetDetail := probeProvider("Microsoft.Jet.OLEDB.4.0", ".mdb")
		if jetInstalled {
			fmt.Println("  [OK] Microsoft.Jet.OLEDB.4.0 (.mdb): 可用")
		} else if runtime.GOARCH == "386" {
			fmt.Println("  [WARN] Microsoft.Jet.OLEDB.4.0 (.mdb): 未检测到 (可选兼容驱动)")
		} else {
			fmt.Println("  [INFO] Microsoft.Jet.OLEDB.4.0 (.mdb): 当前进程位数下不可用或未安装")
		}
		if showAll && jetDetail != "" {
			fmt.Printf("         细节: %s\n", jetDetail)
		}
	} else {
		fmt.Println("  [INFO] Microsoft.Jet.OLEDB.4.0 (.mdb): 64位进程默认跳过")
	}

	if showAll {
		fmt.Println()
		fmt.Println("跨架构安装探测(注册表)...")
		providers := []string{"Microsoft.ACE.OLEDB.12.0", "Microsoft.Jet.OLEDB.4.0"}
		printArchInstallStatus("x86", registry.WOW64_32KEY, providers)
		printArchInstallStatus("x64", registry.WOW64_64KEY, providers)
	}

	fmt.Println()
	fmt.Println("建议:")
	if !aceInstalled {
		fmt.Println("  - 未检测到 ACE 驱动：请安装与当前程序位数匹配的 Access Database Engine")
	} else {
		fmt.Println("  - ACE 驱动可用，可用于 .accdb 和 .mdb")
	}
	if runtime.GOARCH == "386" {
		fmt.Println("  - 当前为 32 位程序，请使用 access-mcp-server-i386.exe")
	} else {
		fmt.Println("  - 当前为 64 位程序，请使用 access-mcp-server-amd64.exe")
	}
	fmt.Println("  - ACE 下载: https://www.microsoft.com/en-us/download/details.aspx?id=54920")

	return 0
}

func probeProvider(providerName string, ext string) (bool, string) {
	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("ADODB.Connection")
	if err != nil {
		return false, err.Error()
	}
	defer unknown.Release()

	conn, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return false, err.Error()
	}
	defer conn.Release()

	probePath := filepath.Join(os.TempDir(), fmt.Sprintf("access-mcp-probe-%d%s", time.Now().UnixNano(), ext))
	connStr := fmt.Sprintf("Provider=%s;Data Source=%s;", providerName, probePath)
	_, err = oleutil.CallMethod(conn, "Open", connStr)
	if err == nil {
		_, _ = oleutil.CallMethod(conn, "Close")
		return true, ""
	}

	errText := strings.ToLower(err.Error())
	if strings.Contains(errText, "provider cannot be found") || strings.Contains(errText, "未找到提供程序") {
		return false, err.Error()
	}
	if strings.Contains(errText, "could not find file") || strings.Contains(errText, "找不到文件") {
		return true, "驱动已加载；临时探测文件不存在属于预期现象"
	}

	// 只要不是 provider-not-found，说明 Provider 已被加载（常见为测试文件不存在）。
	return true, fmt.Sprintf("驱动已加载；探测返回非致命信息: %v", err)
}

func printArchInstallStatus(archLabel string, wow64Flag uint32, providers []string) {
	fmt.Printf("  %s:\n", archLabel)
	for _, providerName := range providers {
		installed, detail := providerInstalledInRegistry(providerName, wow64Flag)
		fmt.Printf("    %s: %s\n", providerName, installStatusText(installed))
		if detail != "" {
			fmt.Printf("      详情: %s\n", detail)
		}
	}
}

func installStatusText(installed bool) string {
	if installed {
		return "已安装"
	}
	return "未安装"
}

func programArchLabel(goarch string) string {
	switch goarch {
	case "386":
		return "32位(i386)"
	case "amd64":
		return "64位(amd64)"
	default:
		return goarch
	}
}

func providerInstalledInRegistry(providerName string, wow64Flag uint32) (bool, string) {
	providerKeyPath := fmt.Sprintf(`SOFTWARE\Classes\%s\CLSID`, providerName)
	providerKey, err := registry.OpenKey(registry.LOCAL_MACHINE, providerKeyPath, registry.QUERY_VALUE|wow64Flag)
	if err != nil {
		return false, err.Error()
	}
	defer providerKey.Close()

	clsid, _, err := providerKey.GetStringValue("")
	if err != nil || strings.TrimSpace(clsid) == "" {
		if err != nil {
			return false, err.Error()
		}
		return false, "未读取到 CLSID"
	}

	inprocKeyPath := fmt.Sprintf(`SOFTWARE\Classes\CLSID\%s\InprocServer32`, clsid)
	inprocKey, err := registry.OpenKey(registry.LOCAL_MACHINE, inprocKeyPath, registry.QUERY_VALUE|wow64Flag)
	if err != nil {
		return false, "已找到 CLSID，但未找到 InprocServer32"
	}
	defer inprocKey.Close()

	dllPath, _, err := inprocKey.GetStringValue("")
	if err != nil || strings.TrimSpace(dllPath) == "" {
		return false, "InprocServer32 为空"
	}

	return true, dllPath
}

// RunConn 测试数据库连接
func RunConn(dbPath, password string) int {
	fmt.Printf("测试连接: %s\n", dbPath)

	conn, err := openDB(dbPath, password)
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
func RunQuery(dbPath, sql, password string) int {
	conn, err := openDB(dbPath, password)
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

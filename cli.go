package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// RunDoctor 诊断Access连接所需的环境和驱动
func RunDoctor() int {
	fmt.Println("=== Access MCP Server 环境诊断 ===")
	fmt.Println()

	fmt.Printf("操作系统: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Println()

	if runtime.GOOS != "windows" {
		fmt.Println("[FAIL] 仅支持Windows系统")
		return 1
	}
	fmt.Println("[OK] Windows系统")

	fmt.Println()
	fmt.Println("检查OLE DB驱动...")

	ole.CoInitialize(0)
	defer ole.CoUninitialize()

	fmt.Print("  Microsoft.ACE.OLEDB.12.0 (.accdb): ")
	if testProvider("Microsoft.ACE.OLEDB.12.0") {
		fmt.Println("已安装")
	} else {
		fmt.Println("未安装")
	}

	fmt.Print("  Microsoft.Jet.OLEDB.4.0 (.mdb): ")
	if testProvider("Microsoft.Jet.OLEDB.4.0") {
		fmt.Println("已安装")
	} else {
		fmt.Println("未安装 (32位系统或已安装ACE可替代)")
	}

	fmt.Println()
	fmt.Println("建议:")
	fmt.Println("  - .accdb 文件需要 Microsoft Access Database Engine 2016/2019")
	fmt.Println("    下载: https://www.microsoft.com/en-us/download/details.aspx?id=54920")
	fmt.Println("  - 如果系统为64位，请安装64位版本的驱动")

	return 0
}

func testProvider(providerName string) bool {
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

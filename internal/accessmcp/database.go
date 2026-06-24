package accessmcp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// escapeConnPassword 转义 OLE DB 连接字符串中的密码值
// 使用单引号包裹，并将内部的单引号双写，防止连接字符串注入
func escapeConnPassword(pw string) string {
	escaped := strings.ReplaceAll(pw, "'", "''")
	return "'" + escaped + "'"
}

// getConnectionString 根据文件扩展名生成正确的连接字符串
func getConnectionString(dbPath, password string) string {
	return buildConnStr(defaultProvider(dbPath), dbPath, password)
}

// defaultProvider 根据扩展名返回默认provider
func defaultProvider(dbPath string) string {
	ext := strings.ToLower(filepath.Ext(dbPath))
	if ext == ".mdb" {
		return "Microsoft.Jet.OLEDB.4.0"
	}
	return "Microsoft.ACE.OLEDB.12.0"
}

// fallbackProvider 根据扩展名返回备用provider（与默认相反）
func fallbackProvider(dbPath string) string {
	ext := strings.ToLower(filepath.Ext(dbPath))
	if ext == ".mdb" {
		return "Microsoft.ACE.OLEDB.12.0"
	}
	return "Microsoft.Jet.OLEDB.4.0"
}

// buildConnStr 用指定provider构建连接字符串
func buildConnStr(provider, dbPath, password string) string {
	pwPart := ""
	if password != "" {
		pwPart = "Jet OLEDB:Database Password=" + escapeConnPassword(password) + ";"
	}
	return fmt.Sprintf(
		"Provider=%s;Data Source=%s;Persist Security Info=False;%s",
		provider, dbPath, pwPart,
	)
}

// openDB 打开Access数据库连接
func openDB(dbPath, password string) (*ole.IDispatch, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if dbPath == "" {
		return nil, fmt.Errorf("db_path不能为空")
	}

	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("解析路径失败: %v", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("数据库文件不存在: %s", absPath)
	}

	ole.CoInitialize(0)

	unknown, err := oleutil.CreateObject("ADODB.Connection")
	if err != nil {
		ole.CoUninitialize()
		return nil, fmt.Errorf("创建ADODB连接失败: %v", err)
	}

	conn, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("获取IDispatch接口失败: %v", err)
	}

	connStr := getConnectionString(absPath, password)
	_, err = oleutil.CallMethod(conn, "Open", connStr)
	if err != nil {
		conn.Release()
		ole.CoUninitialize()
		return openDBFallback(absPath, password)
	}

	return conn, nil
}

// openDBFallback 当主provider失败时尝试备用provider
func openDBFallback(dbPath, password string) (*ole.IDispatch, error) {
	ole.CoInitialize(0)

	unknown, err := oleutil.CreateObject("ADODB.Connection")
	if err != nil {
		ole.CoUninitialize()
		return nil, fmt.Errorf("创建ADODB连接失败: %v", err)
	}

	conn, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("获取IDispatch接口失败: %v", err)
	}

	connStr := buildConnStr(fallbackProvider(dbPath), dbPath, password)
	_, err = oleutil.CallMethod(conn, "Open", connStr)
	if err != nil {
		conn.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("无法连接Access数据库，请确保已安装Microsoft Access Database Engine: %v", err)
	}

	return conn, nil
}

// closeDB 关闭数据库连接
func closeDB(conn *ole.IDispatch) {
	if conn != nil {
		oleutil.CallMethod(conn, "Close")
		conn.Release()
		ole.CoUninitialize()
	}
}

// queryToMapsConn 创建连接、执行查询、关闭连接（便捷函数）
func queryToMapsConn(dbPath, password, sql string) ([]map[string]any, []string, error) {
	conn, err := openDB(dbPath, password)
	if err != nil {
		return nil, nil, err
	}
	defer closeDB(conn)
	return queryToMaps(conn, sql)
}

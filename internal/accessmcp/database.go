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

// getConnectionString 根据文件扩展名生成正确的连接字符串
func getConnectionString(dbPath string) string {
	ext := strings.ToLower(filepath.Ext(dbPath))
	if ext == ".mdb" {
		return fmt.Sprintf(
			"Provider=Microsoft.Jet.OLEDB.4.0;Data Source=%s;Persist Security Info=False;",
			dbPath,
		)
	}
	return fmt.Sprintf(
		"Provider=Microsoft.ACE.OLEDB.12.0;Data Source=%s;Persist Security Info=False;",
		dbPath,
	)
}

// openDB 打开Access数据库连接
func openDB(dbPath string) (*ole.IDispatch, error) {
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

	connStr := getConnectionString(absPath)
	_, err = oleutil.CallMethod(conn, "Open", connStr)
	if err != nil {
		conn.Release()
		ole.CoUninitialize()
		return openDBFallback(absPath)
	}

	return conn, nil
}

// openDBFallback 当主provider失败时尝试备用provider
func openDBFallback(dbPath string) (*ole.IDispatch, error) {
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

	ext := strings.ToLower(filepath.Ext(dbPath))
	var connStr string
	if ext == ".mdb" {
		connStr = fmt.Sprintf(
			"Provider=Microsoft.ACE.OLEDB.12.0;Data Source=%s;Persist Security Info=False;",
			dbPath,
		)
	} else {
		connStr = fmt.Sprintf(
			"Provider=Microsoft.Jet.OLEDB.4.0;Data Source=%s;Persist Security Info=False;",
			dbPath,
		)
	}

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
func queryToMapsConn(dbPath, sql string) ([]map[string]any, []string, error) {
	conn, err := openDB(dbPath)
	if err != nil {
		return nil, nil, err
	}
	defer closeDB(conn)
	return queryToMaps(conn, sql)
}

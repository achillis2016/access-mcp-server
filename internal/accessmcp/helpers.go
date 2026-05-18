package accessmcp

import (
	"fmt"
	"strings"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// getTables 获取所有用户表名
func getTables(conn *ole.IDispatch) ([]string, error) {
	// 方案1: OpenSchema(adSchemaTables) = 20
	tables, err := getTablesViaOpenSchema(conn)
	if err == nil && len(tables) > 0 {
		return tables, nil
	}

	// 方案2: 回退到 MSysObjects
	tables, err = getTablesViaSysObjects(conn)
	if err == nil && len(tables) > 0 {
		return tables, nil
	}

	// 方案3: 回退到 ADOX Catalog
	return getTablesViaADOX(conn)
}

// getTablesViaOpenSchema 通过 OpenSchema(adSchemaTables) 获取表列表
func getTablesViaOpenSchema(conn *ole.IDispatch) ([]string, error) {
	rs, err := oleutil.CallMethod(conn, "OpenSchema", 20)
	if err != nil {
		return nil, err
	}

	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	fieldsObj, err := oleutil.GetProperty(rsDisp, "Fields")
	if err != nil {
		return nil, fmt.Errorf("获取Fields失败: %v", err)
	}
	fieldsDisp := fieldsObj.ToIDispatch()
	if fieldsDisp == nil {
		return nil, fmt.Errorf("获取Fields接口失败")
	}
	defer fieldsDisp.Release()

	var tables []string
	for {
		eofVal, err := oleutil.GetProperty(rsDisp, "EOF")
		if err != nil || eofVal.Val != 0 {
			break
		}

		tName := getFieldFromFields(fieldsDisp, "TABLE_NAME")
		tType := getFieldFromFields(fieldsDisp, "TABLE_TYPE")

		// 过滤掉系统表(以 MSys 开头)和隐藏表(以 USys 开头)
		if tType != "VIEW" && tType != "SYSTEM TABLE" && tName != "" {
			if !strings.HasPrefix(tName, "MSys") && !strings.HasPrefix(tName, "USys") {
				tables = append(tables, tName)
			}
		}

		_, err = oleutil.CallMethod(rsDisp, "MoveNext")
		if err != nil {
			break
		}
	}

	return tables, nil
}

// getFieldFromFields 从 Fields 集合中通过字段名获取值
func getFieldFromFields(fieldsDisp *ole.IDispatch, fieldName string) string {
	if fieldsDisp == nil {
		return ""
	}
	fieldVal, err := oleutil.CallMethod(fieldsDisp, "Item", fieldName)
	if err != nil || fieldVal == nil {
		return ""
	}
	itemDisp := fieldVal.ToIDispatch()
	if itemDisp == nil {
		return ""
	}
	defer itemDisp.Release()
	valResult, err := oleutil.GetProperty(itemDisp, "Value")
	if err != nil {
		return ""
	}
	if valResult == nil {
		return ""
	}
	return valResult.ToString()
}

// getTablesViaSysObjects 通过 MSysObjects 获取表名（回退方案）
func getTablesViaSysObjects(conn *ole.IDispatch) ([]string, error) {
	rs, err := oleutil.CallMethod(conn, "Execute",
		"SELECT Name FROM MSysObjects WHERE Type=1 AND Flags=0 ORDER BY Name")
	if err != nil {
		return nil, fmt.Errorf("查询表列表失败: %v", err)
	}

	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	var tables []string
	for {
		eofVal, err := oleutil.GetProperty(rsDisp, "EOF")
		if err != nil || eofVal.Val != 0 {
			break
		}

		// 使用 Fields.Item(0) 而不是 Fields("Name")，因为 Jet 驱动不支持字符串参数
		fieldsVal, err := oleutil.GetProperty(rsDisp, "Fields")
		if err == nil {
			fieldsDisp := fieldsVal.ToIDispatch()
			if fieldsDisp != nil {
				itemVal, err := oleutil.CallMethod(fieldsDisp, "Item", 0)
				if err == nil && itemVal != nil {
					itemDisp := itemVal.ToIDispatch()
					if itemDisp != nil {
						valResult, err := oleutil.GetProperty(itemDisp, "Value")
						if err == nil {
							tables = append(tables, valResult.ToString())
						}
						itemDisp.Release()
					}
				}
				fieldsDisp.Release()
			}
		}

		_, err = oleutil.CallMethod(rsDisp, "MoveNext")
		if err != nil {
			break
		}
	}

	return tables, nil
}

// getTablesViaADOX 通过 ADOX Catalog 获取表名（最终回退方案）
func getTablesViaADOX(conn *ole.IDispatch) ([]string, error) {
	ole.CoInitialize(0)

	unknown, err := oleutil.CreateObject("ADOX.Catalog")
	if err != nil {
		ole.CoUninitialize()
		return nil, fmt.Errorf("创建ADOX.Catalog失败: %v", err)
	}

	catalog, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("获取Catalog接口失败: %v", err)
	}

	// 设置 ActiveConnection
	_, err = oleutil.PutProperty(catalog, "ActiveConnection", conn)
	if err != nil {
		catalog.Release()
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("设置ActiveConnection失败: %v", err)
	}

	// 获取 Tables 集合
	tablesVal, err := oleutil.GetProperty(catalog, "Tables")
	if err != nil {
		catalog.Release()
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("获取Tables失败: %v", err)
	}
	tablesDisp := tablesVal.ToIDispatch()
	defer tablesDisp.Release()

	countVal, err := oleutil.GetProperty(tablesDisp, "Count")
	if err != nil {
		catalog.Release()
		unknown.Release()
		ole.CoUninitialize()
		return nil, fmt.Errorf("获取表数量失败: %v", err)
	}
	count := int(countVal.Val)

	var tables []string
	for i := 0; i < count; i++ {
		itemVal, err := oleutil.CallMethod(tablesDisp, "Item", i)
		if err != nil || itemVal == nil {
			continue
		}
		itemDisp := itemVal.ToIDispatch()
		if itemDisp != nil {
			nameVal, err := oleutil.GetProperty(itemDisp, "Name")
			typeVal, err2 := oleutil.GetProperty(itemDisp, "Type")
			if err == nil {
				tName := nameVal.ToString()
				tType := ""
				if err2 == nil {
					tType = typeVal.ToString()
				}
				// 只返回 TABLE 类型，排除 VIEW 和 SYSTEMTABLE
				if tType != "VIEW" && tType != "SYSTEMTABLE" {
					tables = append(tables, tName)
				}
			}
			itemDisp.Release()
		}
	}

	catalog.Release()
	unknown.Release()
	ole.CoUninitialize()

	return tables, nil
}

// validateTable 验证表名是否存在
func validateTable(conn *ole.IDispatch, tableName string) error {
	tables, err := getTables(conn)
	if err != nil {
		return err
	}
	for _, t := range tables {
		if t == tableName {
			return nil
		}
	}
	return fmt.Errorf("表'%s'不存在", tableName)
}

// queryToMaps 执行查询并返回map数组
func queryToMaps(conn *ole.IDispatch, sql string) ([]map[string]any, []string, error) {
	rs, err := oleutil.CallMethod(conn, "Execute", sql)
	if err != nil {
		return nil, nil, fmt.Errorf("执行SQL失败: %v\nSQL: %s", err, sql)
	}

	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	fieldsObj, err := oleutil.GetProperty(rsDisp, "Fields")
	if err != nil {
		return nil, nil, fmt.Errorf("获取Fields失败: %v", err)
	}
	fieldsDisp := fieldsObj.ToIDispatch()
	defer fieldsDisp.Release()

	countVal, err := oleutil.GetProperty(fieldsDisp, "Count")
	if err != nil {
		return nil, nil, fmt.Errorf("获取列数失败: %v", err)
	}
	colCount := int(countVal.Val)

	var columns []string
	for i := 0; i < colCount; i++ {
		fieldVal, err := oleutil.CallMethod(fieldsDisp, "Item", i)
		if err == nil {
			fieldDisp := fieldVal.ToIDispatch()
			if fieldDisp != nil {
				nameVal, err := oleutil.GetProperty(fieldDisp, "Name")
				if err == nil {
					columns = append(columns, nameVal.ToString())
				}
				fieldDisp.Release()
			}
		}
	}

	var results []map[string]any
	for {
		eofVal, err := oleutil.GetProperty(rsDisp, "EOF")
		if err != nil || eofVal.Val != 0 {
			break
		}

		row := make(map[string]any)
		for i, col := range columns {
			fieldVal, err := oleutil.CallMethod(fieldsDisp, "Item", i)
			if err == nil {
				fieldDisp := fieldVal.ToIDispatch()
				if fieldDisp != nil {
					valResult, err := oleutil.GetProperty(fieldDisp, "Value")
					if err == nil {
						row[col] = variantToGo(valResult)
					}
					fieldDisp.Release()
				}
			}
		}
		results = append(results, row)

		_, err = oleutil.CallMethod(rsDisp, "MoveNext")
		if err != nil {
			break
		}
	}

	return results, columns, nil
}

// querySingleValue 执行查询返回单个值
func querySingleValue(conn *ole.IDispatch, sql string) (any, error) {
	results, _, err := queryToMaps(conn, sql)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, nil
	}
	for _, v := range results[0] {
		return v, nil
	}
	return nil, nil
}

// executeNonQuery 执行非查询SQL
func executeNonQuery(conn *ole.IDispatch, sql string) (int64, error) {
	rs, err := oleutil.CallMethod(conn, "Execute", sql)
	if err != nil {
		return 0, fmt.Errorf("执行SQL失败: %v\nSQL: %s", err, sql)
	}

	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	recordsVal, err := oleutil.GetProperty(rsDisp, "RecordsAffected")
	if err != nil {
		return 0, nil
	}
	return int64(recordsVal.Val), nil
}

// getColumns 获取表的列信息（名称和类型）
func getColumns(conn *ole.IDispatch, tableName string) ([]string, []string, int, error) {
	rs, err := oleutil.CallMethod(conn, "Execute",
		fmt.Sprintf("SELECT TOP 1 * FROM %s", quoteTableName(tableName)))
	if err != nil {
		return nil, nil, 0, err
	}

	rsDisp := rs.ToIDispatch()
	defer rsDisp.Release()

	fieldsObj, _ := oleutil.GetProperty(rsDisp, "Fields")
	fieldsDisp := fieldsObj.ToIDispatch()
	defer fieldsDisp.Release()

	countVal, _ := oleutil.GetProperty(fieldsDisp, "Count")
	colCount := int(countVal.Val)

	var names []string
	var types []string
	for i := 0; i < colCount; i++ {
		fieldVal, _ := oleutil.CallMethod(fieldsDisp, "Item", i)
		if fieldVal != nil {
			fieldDisp := fieldVal.ToIDispatch()
			if fieldDisp != nil {
				nameVal, _ := oleutil.GetProperty(fieldDisp, "Name")
				typeVal, _ := oleutil.GetProperty(fieldDisp, "Type")
				names = append(names, nameVal.ToString())
				types = append(types, fmt.Sprintf("%v", typeVal.Val))
				fieldDisp.Release()
			}
		}
	}

	return names, types, colCount, nil
}

// formatTableOutput 将查询结果格式化为表格字符串
func formatTableOutput(results []map[string]any, columns []string) string {
	var result strings.Builder
	if len(columns) > 0 {
		result.WriteString(strings.Join(columns, " | "))
		result.WriteString("\n")
		result.WriteString(strings.Repeat("-", 80))
		result.WriteString("\n")
	}
	for _, row := range results {
		var vals []string
		for _, col := range columns {
			vals = append(vals, fmt.Sprintf("%v", row[col]))
		}
		result.WriteString(strings.Join(vals, " | "))
		result.WriteString("\n")
	}
	return result.String()
}

// variantToGo 将OLE Variant转换为Go类型
func variantToGo(v *ole.VARIANT) any {
	if v == nil {
		return nil
	}
	switch v.VT {
	case ole.VT_NULL:
		return nil
	case ole.VT_EMPTY:
		return nil
	case ole.VT_BOOL:
		return (v.Val & 0xffff) != 0
	case ole.VT_I1, ole.VT_I2, ole.VT_I4, ole.VT_INT:
		return v.Val
	case ole.VT_UI1, ole.VT_UI2, ole.VT_UI4, ole.VT_UINT:
		return uint(v.Val)
	case ole.VT_R4:
		return *(*float32)(unsafe.Pointer(&v.Val))
	case ole.VT_R8:
		return *(*float64)(unsafe.Pointer(&v.Val))
	case ole.VT_BSTR:
		return v.ToString()
	case ole.VT_DATE:
		return v.ToString()
	case ole.VT_CY:
		// VT_CY 存储的是 int64（金额 × 10000）
		return float64(v.Val) / 10000.0
	default:
		return v.ToString()
	}
}

// quoteTableName 安全地引用表名/列名
func quoteTableName(name string) string {
	return "[" + name + "]"
}

// isSelectQuery 判断是否为SELECT查询
func isSelectQuery(sql string) bool {
	trimmed := strings.TrimSpace(strings.ToUpper(sql))
	return strings.HasPrefix(trimmed, "SELECT") || strings.HasPrefix(trimmed, "WITH")
}

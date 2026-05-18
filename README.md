# access-mcp-server

MS Access 数据库 MCP Server，使用 Go 实现，支持 .accdb 和 .mdb 文件。

## 快速开始

### 前置条件

- Go 1.25+
- Windows 系统
- 已安装 [Microsoft Access Database Engine](https://www.microsoft.com/en-us/download/details.aspx?id=54920)（ACE OLEDB 驱动）

### 编译

```bash
go build -o access-mcp-server.exe .
```

### 配置

在 Claude Desktop 或其他 MCP 客户端的配置中添加：

```json
{
  "mcpServers": {
    "access-mcp-server": {
      "command": "access-mcp-server.exe",
      "args": []
    }
  }
}
```

## 可用工具

| 工具 | 说明 |
|------|------|
| `discover_database` | 获取数据库完整概览：所有表、列、行数 |
| `get_schema_summary` | 获取数据库概要：所有表名、行数、列数 |
| `list_tables` | 列出所有表 |
| `show_table` | 显示表结构和5行示例数据 |
| `explain_table` | 获取表详细解释：列类型、示例数据、关系 |
| `list_columns` | 列出表的所有列信息 |
| `get_table_info` | 获取表详细信息：行数、列、示例数据 |
| `list_indexes` | 列出索引信息 |
| `query_database` | 执行SQL查询 |
| `execute_sql` | 执行任意SQL语句 |
| `smart_query` | 用自然语言提问，自动构建查询 |
| `get_query_plan` | 分析查询执行信息 |
| `get_database_info` | 获取数据库文件信息 |
| `backup_database` | 备份数据库 |
| `export_data` | 导出表数据为CSV或JSON |
| `import_data` | 从CSV或JSON导入数据 |

## 注意事项

- 所有工具都需要 `db_path` 参数指定数据库文件路径
- `.accdb` 文件使用 `Microsoft.ACE.OLEDB.12.0` 驱动
- `.mdb` 文件使用 `Microsoft.Jet.OLEDB.4.0` 驱动
- 如果主驱动失败，会自动尝试备用驱动

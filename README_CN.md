# access-mcp-server

> Author: **achillis**

Microsoft Access 数据库 (.accdb / .mdb) 的 MCP Server，使用 Go 实现。

**语言:** [English](README.md) | [中文](README_CN.md)

## 前置条件

- **Windows 7 或更高版本**（通过 COM 自动化调用 OLE DB）
- **已安装 Microsoft Access** 或 **Microsoft Access Database Engine**
- **程序架构必须与驱动匹配**：32 位程序只能调用 32 位 OLE DB 驱动，64 位程序只能调用 64 位驱动
  - 如果安装的是 32 位 Access，请使用 `GOARCH=386` 编译
  - 如果安装的是 64 位 Access，请使用 `GOARCH=amd64` 编译

> **Windows 7 支持：** 虽然本项目使用 Go 1.25.7 编译，但仍可在 Windows 7 及更高版本上运行。感谢 [go-legacy-win7](https://github.com/thongtech/go-legacy-win7) 项目使其成为可能。**不支持 Windows XP**。

## 下载

- [GitHub Releases](https://github.com/achillis2016/access-mcp-server/releases)
- [Gitee Releases](https://gitee.com/achillis/access-mcp-server/releases)

## MCP 客户端配置

在 MCP 客户端配置中添加。**程序名称必须与驱动架构匹配**：

```json
{
  "mcpServers": {
    "access-mcp-server": {
      "command": "access-mcp-server-i386.exe",
      "args": []
    }
  }
}
```

如果通过 `go install` 安装，二进制文件位于 `%GOPATH%\bin\access-mcp-server.exe`。默认情况下 GOPATH 位于 `C:\Users\<用户名>\go`，即完整路径为：

```
C:\Users\<用户名>\go\bin\access-mcp-server.exe
```

> 如果已将 `%GOPATH%\bin` 添加到 `PATH` 环境变量，可直接通过 `access-mcp-server.exe doctor` 运行。

根据驱动架构重命名后在 MCP 配置中使用：
- 32 位 OLE DB 驱动重命名为 `access-mcp-server-i386.exe`
- 64 位 OLE DB 驱动重命名为 `access-mcp-server-amd64.exe`

如果使用发布版本：
- 32 位 OLE DB 驱动使用 `access-mcp-server-i386.exe`
- 64 位 OLE DB 驱动使用 `access-mcp-server-amd64.exe`

## MCP 工具

| 工具 | 说明 |
|------|------|
| `discover_database` | 获取数据库完整概览：表、列、行数 |
| `get_schema_summary` | 数据库概要：表名、行列数 |
| `list_tables` | 列出所有表 |
| `show_table` | 显示表结构和 5 行示例数据 |
| `explain_table` | 表详细解释：列、类型、关系 |
| `list_columns` | 列出表的所有列信息 |
| `get_table_info` | 表详细信息：行数、列、示例数据 |
| `list_indexes` | 列出数据库或指定表的索引信息 |
| `query_database` | 执行 SQL 查询 |
| `execute_sql` | 执行任意 SQL（SELECT、INSERT、UPDATE、DELETE、DDL） |
| `smart_query` | 自然语言提问，自动构建查询 |
| `get_database_info` | 数据库文件信息：大小、修改时间、表数量 |
| `backup_database` | 备份数据库文件 |
| `export_data` | 导出表数据为 CSV 或 JSON |
| `import_data` | 从 CSV 或 JSON 导入数据到表 |

## 安装

### 通过 `go install`

```bash
go install github.com/achillis2016/access-mcp-server/cmd/access-mcp-server@latest
```

二进制文件将安装到 `%GOPATH%\bin\access-mcp-server.exe`（默认为 `C:\Users\<用户名>\go\bin\`）。

### 从源码编译

必须编译与已安装的 OLE DB 驱动架构匹配的版本：

```bat
build_rel.bat
```

或手动编译：

```bat
REM 32 位（匹配 32 位 Access / ACE 驱动）
set GOARCH=386
go build -o bin\access-mcp-server-i386.exe -ldflags="-s -w" ./cmd/access-mcp-server

REM 64 位（匹配 64 位 Access / ACE 驱动）
set GOARCH=amd64
go build -o bin\access-mcp-server-amd64.exe -ldflags="-s -w" ./cmd/access-mcp-server
```

二进制文件输出到 `bin/` 目录。

## CLI 命令

| 命令 | 用法 | 说明 |
|------|------|------|
| `doctor` | `access-mcp-server-i386.exe doctor [all]` | 诊断环境和驱动安装情况（默认仅检测当前程序架构推荐项；`all` 输出完整探测细节） |
| `conn`   | `access-mcp-server-i386.exe conn <db_path> [password]` | 测试数据库连接，列出表 |
| `query`  | `access-mcp-server-i386.exe query <db_path> "<sql>" [password]` | 执行 SQL 并输出结果 |
| `-h`, `--help` | `access-mcp-server-i386.exe -h` | 打印帮助信息并退出 |

## MCP 工具参数

所有数据库工具现在都支持可选的 `db_password` 参数，用于连接受密码保护的数据库：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `db_password` | string | 否 | 数据库密码，如数据库没有密码则留空 |

## 常见问题

**"未找到提供程序" / "Provider not found"**：驱动架构与程序不匹配。
- 安装对应架构的 Access Database Engine（32 位或 64 位）
- 或使用匹配的 `GOARCH` 重新编译（见 `build_rel.bat`）

**`doctor` 输出与实际连接不一致**：请先确认使用的是匹配位数的可执行文件。
- `doctor` 默认只检查当前进程位数下的推荐驱动，减少跨位数误报
- 需要完整探测信息时使用 `doctor all`

**"MSysObjects 上没有读取数据权限"**：正常现象，服务端会自动回退到 `OpenSchema` API。

### 如何设置 MSysObjects 访问权限（使表发现功能更稳定）

虽然服务端有 OpenSchema 和 ADOX 作为回退方案，但为 `.mdb` 文件设置 MSysObjects 的读取权限可以获得更准确的表发现结果。步骤如下：

**步骤 1：显示系统对象**

打开 Access → **文件** → **选项** → **当前数据库** → **导航** → **导航选项**，勾选"显示系统对象"：

![步骤1](img/step1.png)

**步骤 2：进入用户与权限设置**

**文件** → **信息** → **用户和权限** → **用户与组权限**：

![步骤2](img/step2.png)

**步骤 3：授予 MSysObjects 读取权限**

在"用户与组权限"窗口中，选择"管理员"用户，选中 `MSysObjects` 表，勾选"读取数据"权限，点击"确定"：

![步骤3](img/step3.png)

设置完成后，`list_tables`、`discover_database`、`show_table` 等表发现工具将能正确识别所有用户表。

## 许可证

见 [LICENSE](LICENSE)。

## 致谢

- [sqlite-mcp-server](https://github.com/ClaudiuJitea/sqlite-mcp-server) — MCP Server 架构设计灵感来源
- [go-legacy-win7](https://github.com/thongtech/go-legacy-win7) — 使本项目能在 Windows 7 上运行

## 免责声明

并非所有功能都得到了充分测试。如果发现任何 Bug，欢迎提交 Issue。

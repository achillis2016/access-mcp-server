package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/achillis2016/access-mcp-server/internal/accessmcp"
)

const usage = `Access MCP Server - Access 数据库 MCP 服务

用法:
  access-mcp-server                  启动 MCP stdio 服务
  access-mcp-server doctor [all]     诊断 Access 连接环境
  access-mcp-server conn <db_path> [password]    测试数据库连接
  access-mcp-server query <db_path> <sql> [password]  执行 SQL 查询
  access-mcp-server -h, --help       显示此帮助信息

选项:
  -h, --help    打印帮助信息并退出
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-h", "--help":
			fmt.Print(usage)
			os.Exit(0)
		case "doctor":
			showAll := false
			if len(os.Args) > 2 {
				if strings.EqualFold(os.Args[2], "all") {
					showAll = true
				} else {
					fmt.Fprintln(os.Stderr, "用法: access-mcp-server doctor [all]")
					os.Exit(1)
				}
			}
			os.Exit(accessmcp.RunDoctor(showAll))
		case "conn":
			if len(os.Args) < 3 {
				fmt.Fprintln(os.Stderr, "用法: access-mcp-server conn <db_path> [password]")
				os.Exit(1)
			}
			password := ""
			if len(os.Args) >= 4 {
				password = os.Args[3]
			}
			os.Exit(accessmcp.RunConn(os.Args[2], password))
		case "query":
			if len(os.Args) < 4 {
				fmt.Fprintln(os.Stderr, "用法: access-mcp-server query <db_path> <sql> [password]")
				os.Exit(1)
			}
			password := ""
			if len(os.Args) >= 5 {
				password = os.Args[4]
			}
			os.Exit(accessmcp.RunQuery(os.Args[2], os.Args[3], password))
		default:
			fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", os.Args[1])
			fmt.Fprint(os.Stderr, usage)
			os.Exit(1)
		}
	}

	s := accessmcp.NewServer()
	accessmcp.RegisterTools(s)

	if err := accessmcp.ServeStdio(s); err != nil {
		println("Server error: " + err.Error())
	}
}

package main

import (
	"context"
	"fmt"
	"net"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	ctx := gctx.GetInitCtx()

	// 1. 测试 DNS 解析
	fmt.Println("=== DNS 解析测试 ===")
	ips, err := net.LookupHost("bt.130.baiqb.com")
	if err != nil {
		fmt.Printf("❌ DNS 解析失败: %v\n", err)
	} else {
		fmt.Printf("✅ DNS 解析成功: %v\n", ips)
	}

	// 2. 测试 TCP 连接（MySQL 端口 3306）
	fmt.Println("\n=== TCP 连接测试 ===")
	conn, err := net.DialTimeout("tcp", "bt.130.baiqb.com:13006", 5*time.Second)
	if err != nil {
		fmt.Printf("❌ TCP 连接失败: %v\n", err)
	} else {
		fmt.Printf("✅ TCP 连接成功！本地地址: %v\n", conn.LocalAddr())
		conn.Close()
	}

	// 3. 测试 MySQL
	fmt.Println("\n=== MySQL 连接测试 ===")
	db := g.DB()
	ctx2, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 查询数据库版本
	result, err := db.GetAll(ctx2, "SELECT VERSION() as ver")
	if err != nil {
		fmt.Printf("❌ MySQL 连接失败: %v\n", err)
		return
	}
	fmt.Printf("✅ MySQL 连接成功！版本: %v\n", result[0]["ver"])

	// 4. 查看已有表
	fmt.Println("\n=== 已有表 ===")
	tables, err := db.GetAll(ctx2, "SHOW TABLES")
	if err != nil {
		fmt.Printf("❌ 查询表失败: %v\n", err)
		return
	}
	if len(tables) == 0 {
		fmt.Println("⚠️  数据库为空，需要初始化表结构")
	} else {
		fmt.Printf("✅ 已有 %d 个表:\n", len(tables))
		for i, row := range tables {
			if i < 10 {
				for _, v := range row {
					fmt.Printf("  - %v\n", v)
				}
			}
		}
		if len(tables) > 10 {
			fmt.Printf("  ... 还有 %d 个表\n", len(tables)-10)
		}
	}
}

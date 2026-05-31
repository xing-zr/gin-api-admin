package main

import (
	"flag"
	"fmt"

	"github.com/xing-zr/gin-api-admin/app"
	"github.com/xing-zr/gin-api-admin/database"
	"github.com/xing-zr/gin-api-admin/database/seeds"
)

var (
	MigratePtr = flag.Bool("migrate", false, "迁移数据库")
	SeederPtr  = flag.Bool("seeder", false, "填充数据")
)

func main() {
	// 初始化
	app.Init(".")
	// 解析命令行参数
	flag.Parse()

	if *MigratePtr {
		// 数据迁移
		database.Migration()
	} else if *SeederPtr {
		// 数据填充
		// 数据填充
		var seederName string
		fmt.Print("enter seeder name:")
		fmt.Scan(&seederName)
		if seederName == "all" {
			// 填充全部数据
			seeds.SeedAll()
		} else {
			seeds.SeedSingle(seederName)
		}
	} else {
		// 启动http服务
		httpServer := app.Server{}
		httpServer.Run()
	}

}

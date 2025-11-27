package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/handlers"
	"github.com/zhangkai/dlkit-v2/internal/middleware"
	"github.com/zhangkai/dlkit-v2/internal/service"
)

func main() {
	// 打印启动信息
	log.Println("==============================================")
	log.Println("    DL-Kit-V2 无盘系统控制平台")
	log.Println("    Version: 2.0.0")
	log.Println("==============================================")

	// 初始化数据库
	if err := database.InitDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.Close()

	// 启动PXE服务（如果启用）
	if config.GlobalConfig.PXE.Enable {
		log.Println("正在启动 PXE 服务...")
		go startPXEServices()
	}

	// 设置Gin模式
	gin.SetMode(config.GlobalConfig.Server.Mode)

	// 创建Gin引擎
	r := gin.New()

	// 注册全局中间件
	r.Use(middleware.Recover())         // Panic恢复
	r.Use(middleware.CORS())            // 跨域支持
	r.Use(middleware.OperationRecord()) // 操作日志
	r.Use(gin.Logger())                 // Gin日志

	// API路由组
	api := r.Group("/api")
	{
		// 注册Leader权限检查中间件
		api.Use(middleware.LeaderCheck())

		// 注册路由
		handlers.RegisterWorkstationRoutes(api)
		handlers.RegisterVolumeRoutes(api)
		handlers.RegisterScopeRoutes(api)
		handlers.RegisterGroupRoutes(api)
		handlers.RegisterPNPRoutes(api)
		handlers.RegisterHardwareRoutes(api)
		handlers.RegisterSystemRoutes(api)
	}

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"role":   config.GlobalConfig.Cluster.Role,
		})
	})

	// 启动服务
	addr := fmt.Sprintf("%s:%d",
		config.GlobalConfig.Server.Host,
		config.GlobalConfig.Server.Port,
	)

	log.Printf("服务启动在: http://%s", addr)
	log.Printf("当前角色: %s", config.GlobalConfig.Cluster.Role)
	log.Printf("数据库类型: %s", config.GlobalConfig.Database.Type)

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func startPXEServices() {
	conf := config.GlobalConfig.PXE

	// 启动DHCP服务
	dhcpService := service.NewDHCPService(
		conf.ServerIP,
		conf.StartIP,
		conf.EndIP,
		conf.TFTPServer,
		conf.BootFile,
	)
	
	go func() {
		if err := dhcpService.Start(conf.DHCPPort); err != nil {
			log.Printf("DHCP服务启动失败: %v", err)
		}
	}()

	// 启动TFTP服务
	tftpService := service.NewTFTPService(conf.TFTPRoot)
	
	go func() {
		if err := tftpService.Start(conf.TFTPPort); err != nil {
			log.Printf("TFTP服务启动失败: %v", err)
		}
	}()
}

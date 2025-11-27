package middleware

import (
	"bytes"
	"io"
	"log"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
)

// OperationRecord 操作日志记录中间件
func OperationRecord() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录开始时间
		startTime := time.Now()

		// 读取请求体 (需要保存以便后续使用)
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			// 重新写入请求体以供后续使用
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 处理请求
		c.Next()

		// 计算耗时
		duration := time.Since(startTime)

		// 记录日志到控制台
		log.Printf("[%s] %s %s | Status: %d | Duration: %v | IP: %s",
			c.Request.Method,
			c.Request.URL.Path,
			c.Request.URL.RawQuery,
			c.Writer.Status(),
			duration,
			c.ClientIP(),
		)

		// 只记录 API 接口的写操作到数据库
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") && isWriteOperation(path) {
			// 异步写入数据库，避免阻塞请求
			go saveOperationLog(
				c.Request.Method,
				path,
				c.Request.URL.RawQuery,
				string(requestBody),
				c.Writer.Status(),
				duration.Milliseconds(),
				c.ClientIP(),
				c.Request.UserAgent(),
			)
		}
	}
}

// isWriteOperation 判断是否为写操作
func isWriteOperation(path string) bool {
	writeOps := []string{
		"create", "update", "remove", "delete", "initial",
		"rename", "merge", "mount", "unmount", "import", "export",
		"shutdown", "awake", "restart", "forbid", "allow",
		"startSuper", "stopSuper", "importMac",
		"addDisk", "createL2Cache", "localUpdate", "localUpload",
		"clear",
	}

	for _, op := range writeOps {
		if strings.Contains(path, op) {
			return true
		}
	}
	return false
}

// saveOperationLog 保存操作日志到数据库
func saveOperationLog(method, path, query, body string, status int, duration int64, ip, userAgent string) {
	// 解析模块和操作类型
	module, action := parseModuleAndAction(path)

	// 截断过长的请求体
	if len(body) > 2000 {
		body = body[:2000] + "...(truncated)"
	}

	// 创建日志记录
	logRecord := models.OperationLog{
		Method:      method,
		Path:        path,
		Query:       query,
		Body:        body,
		Status:      status,
		Duration:    duration,
		IP:          ip,
		UserAgent:   userAgent,
		Module:      module,
		Action:      action,
		Description: generateDescription(module, action),
	}

	// 保存到数据库
	if err := database.DB.Create(&logRecord).Error; err != nil {
		log.Printf("保存操作日志失败: %v", err)
	}
}

// parseModuleAndAction 解析模块和操作类型
func parseModuleAndAction(path string) (module, action string) {
	// 移除 /api/ 前缀
	path = strings.TrimPrefix(path, "/api/")
	parts := strings.Split(path, "/")

	if len(parts) >= 1 {
		module = parts[0]
	}
	if len(parts) >= 2 {
		action = parts[1]
	}

	return module, action
}

// generateDescription 生成操作描述
func generateDescription(module, action string) string {
	moduleNames := map[string]string{
		"workstation":     "工作站",
		"workstationCtrl": "工作站控制",
		"volume":          "卷",
		"scope":           "场所",
		"group":           "分组",
		"pnp":             "PNP驱动",
		"hardware":        "硬件",
		"system":          "系统",
	}

	actionNames := map[string]string{
		"create":       "创建",
		"update":       "更新",
		"remove":       "删除",
		"query":        "查询",
		"initial":      "初始化",
		"rename":       "重命名",
		"merge":        "合并",
		"smartMerge":   "智能合并",
		"mount":        "挂载",
		"unmount":      "卸载",
		"import":       "导入",
		"export":       "导出",
		"shutdown":     "关机",
		"awake":        "唤醒",
		"restart":      "重启",
		"forbid":       "禁用",
		"allow":        "启用",
		"startSuper":   "开启超级模式",
		"stopSuper":    "关闭超级模式",
		"importMac":    "导入MAC",
		"exportMac":    "导出MAC",
		"addDisk":      "添加磁盘",
		"createL2Cache": "创建二级缓存",
		"localUpdate":  "更新驱动",
		"localUpload":  "上传驱动",
		"clear":        "清理",
	}

	moduleName := moduleNames[module]
	if moduleName == "" {
		moduleName = module
	}

	actionName := actionNames[action]
	if actionName == "" {
		actionName = action
	}

	return actionName + moduleName
}

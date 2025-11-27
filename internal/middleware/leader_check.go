package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/pkg/common"
	"strings"
)

// LeaderCheck Leader权限检查中间件
// 只有Leader节点可以执行写操作 (create, update, remove等)
func LeaderCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取当前节点角色
		role := config.GlobalConfig.Cluster.Role

		// 获取请求路径
		path := c.Request.URL.Path

		// 判断是否为写操作
		isWriteOperation := isWriteOp(path)

		// 如果是写操作且当前节点不是Leader,拒绝请求
		if isWriteOperation && role != "leader" {
			common.Unauthorized(c, "当前节点为Follower,不允许执行写操作")
			c.Abort()
			return
		}

		c.Next()
	}
}

// isWriteOp 判断是否为写操作
func isWriteOp(path string) bool {
	writeOps := []string{
		"create",
		"update",
		"remove",
		"delete",
		"initial",
		"rename",
		"merge",
		"mount",
		"unmount",
		"import",
		"export",
		"shutdown",
		"awake",
		"restart",
		"forbid",
		"allow",
		"startSuper",
		"stopSuper",
		"importMac",
		"addDisk",
		"createL2Cache",
		"localUpdate",
		"localUpload",
	}

	for _, op := range writeOps {
		if strings.Contains(path, op) {
			return true
		}
	}

	return false
}

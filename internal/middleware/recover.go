package middleware

import (
	"fmt"
	"log"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// Recover Panic恢复中间件
func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 打印堆栈信息
				log.Printf("Panic recovered: %v\n%s", err, debug.Stack())

				// 返回错误响应
				common.InternalError(c, fmt.Errorf("%v", err))

				c.Abort()
			}
		}()

		c.Next()
	}
}

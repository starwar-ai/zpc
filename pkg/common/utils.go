package common

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// GenerateGUID 生成GUID (带花括号的UUID格式)
func GenerateGUID() string {
	u := uuid.New()
	return fmt.Sprintf("{%s}", strings.ToUpper(u.String()))
}

// ValidateGUID 验证GUID格式
func ValidateGUID(guid string) bool {
	if len(guid) != 38 {
		return false
	}
	if !strings.HasPrefix(guid, "{") || !strings.HasSuffix(guid, "}") {
		return false
	}
	_, err := uuid.Parse(guid[1:37])
	return err == nil
}

// ValidateMAC 验证MAC地址格式
func ValidateMAC(mac string) bool {
	// 格式: AA:BB:CC:DD:EE:FF
	parts := strings.Split(mac, ":")
	if len(parts) != 6 {
		return false
	}
	for _, part := range parts {
		if len(part) != 2 {
			return false
		}
	}
	return true
}

// NormalizeMAC 标准化MAC地址 (转大写,使用冒号分隔)
func NormalizeMAC(mac string) string {
	// 移除常见分隔符
	mac = strings.ReplaceAll(mac, "-", ":")
	mac = strings.ReplaceAll(mac, ".", ":")
	mac = strings.ToUpper(mac)
	return mac
}

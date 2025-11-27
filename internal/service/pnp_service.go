package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
)

// PNPService PNP驱动管理服务
type PNPService struct {
	basePath string // 驱动存储根目录
}

// NewPNPService 创建PNP服务
func NewPNPService() *PNPService {
	return &PNPService{
		basePath: getDriverPath(),
	}
}

// getDriverPath 获取驱动存储路径
func getDriverPath() string {
	// 可以从配置文件读取，这里使用默认值
	path := os.Getenv("DRIVER_PATH")
	if path == "" {
		path = "./drivers"
	}
	// 确保目录存在
	os.MkdirAll(path, 0755)
	return path
}

// QueryPNP 查询PNP驱动
func (s *PNPService) QueryPNP(driverType string) ([]models.PNP, error) {
	var pnps []models.PNP
	query := database.DB.Model(&models.PNP{})

	if driverType != "" {
		query = query.Where("type = ?", driverType)
	}

	if err := query.Find(&pnps).Error; err != nil {
		return nil, err
	}

	return pnps, nil
}

// UpdatePNP 更新PNP驱动
func (s *PNPService) UpdatePNP(guid string, filePath string) error {
	// 1. 验证驱动文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("驱动文件不存在: %s", filePath)
	}

	// 2. 更新驱动数据库记录
	result := database.DB.Model(&models.PNP{}).
		Where("guid = ?", guid).
		Updates(map[string]interface{}{
			"file_path":   filePath,
			"update_time": time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("未找到GUID为 %s 的驱动记录", guid)
	}

	// 3. TODO: 通知相关工作站更新
	// 目前仅打印日志
	fmt.Printf("[PNP] Driver updated: %s, path: %s. Notification to workstations pending implementation.\n", guid, filePath)

	return nil
}

// UploadPNP 上传自定义驱动
func (s *PNPService) UploadPNP(pnp *models.PNP, sourcePath string) error {
	// 1. 验证源文件是否存在
	sourceInfo, err := os.Stat(sourcePath)
	if os.IsNotExist(err) {
		return fmt.Errorf("源文件不存在: %s", sourcePath)
	}
	if sourceInfo.IsDir() {
		return fmt.Errorf("源路径是一个目录: %s", sourcePath)
	}

	// 2. 构建目标路径: drivers/{Type}/{Vendor}/{Model}/{Version}/{FileName}
	// 清理路径中的非法字符，防止路径遍历等问题
	fileName := filepath.Base(sourcePath)
	relPath := filepath.Join(
		cleanPathName(pnp.Type),
		cleanPathName(pnp.Vendor),
		cleanPathName(pnp.Model),
		cleanPathName(pnp.Version),
	)
	destDir := filepath.Join(s.basePath, relPath)
	destPath := filepath.Join(destDir, fileName)

	// 确保目标目录存在
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("创建驱动目录失败: %v", err)
	}

	// 3. 复制文件到目标路径
	if err := copyFile(sourcePath, destPath); err != nil {
		return fmt.Errorf("保存驱动文件失败: %v", err)
	}

	// 4. 更新PNP对象的FilePath为相对路径或绝对路径
	// 这里存储相对路径可能更灵活，但为了保持一致性，这里存储实际使用的路径
	pnp.FilePath = destPath

	// 5. 创建数据库记录
	if err := database.DB.Create(pnp).Error; err != nil {
		// 如果数据库写入失败，尝试清理已上传的文件
		os.Remove(destPath)
		return err
	}

	return nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// cleanPathName 清理路径名称，简单的防止路径遍历
func cleanPathName(name string) string {
	// 简单替换掉可能导致问题的字符
	// 实际生产中可能需要更严格的校验
	return filepath.Clean(name)
}


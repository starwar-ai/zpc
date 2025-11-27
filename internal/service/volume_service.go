package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/internal/database"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"github.com/zhangkai/dlkit-v2/pkg/common"
)

// VolumeService 卷管理服务
type VolumeService struct {
	basePath string // 卷存储根目录
}

// NewVolumeService 创建卷管理服务
func NewVolumeService() *VolumeService {
	return &VolumeService{
		basePath: getVolumePath(),
	}
}

// getVolumePath 获取卷存储路径
func getVolumePath() string {
	// 可以从配置文件读取，这里使用默认值
	path := os.Getenv("VOLUME_PATH")
	if path == "" {
		path = "./volumes"
	}
	// 确保目录存在
	os.MkdirAll(path, 0755)
	return path
}

// CreateVolume 创建卷
func (vs *VolumeService) CreateVolume(vol *models.Volume, sourceFile string) error {
	// 生成卷文件路径
	volumePath := vs.getVolumeFilePath(vol)

	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(volumePath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 如果提供了源文件，复制文件
	if sourceFile != "" {
		if err := vs.copyFile(sourceFile, volumePath); err != nil {
			return fmt.Errorf("复制文件失败: %v", err)
		}
	} else {
		// 创建空的差分卷文件
		if vol.ParentGUID != "" {
			if err := vs.createDiffVolume(vol, volumePath); err != nil {
				return fmt.Errorf("创建差分卷失败: %v", err)
			}
		} else {
			// 创建空基础卷（实际应该从模板或者上传）
			file, err := os.Create(volumePath)
			if err != nil {
				return fmt.Errorf("创建卷文件失败: %v", err)
			}
			file.Close()
		}
	}

	// 获取文件大小
	fileInfo, err := os.Stat(volumePath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %v", err)
	}
	vol.Size1 = fileInfo.Size()
	vol.Path1 = volumePath

	return nil
}

// createDiffVolume 创建差分卷
func (vs *VolumeService) createDiffVolume(vol *models.Volume, diffPath string) error {
	// 获取父卷信息
	var parentVol models.Volume
	if err := database.DB.Where("guid = ?", vol.ParentGUID).First(&parentVol).Error; err != nil {
		return fmt.Errorf("父卷不存在: %v", err)
	}

	// 差分卷格式说明：
	// 在实际的无盘系统中，通常使用以下格式：
	// 1. QCOW2 (QEMU Copy-On-Write version 2) - 支持差分、压缩、加密
	// 2. VHD/VHDX (Virtual Hard Disk) - Microsoft虚拟硬盘格式
	// 3. 自定义格式 - 根据具体需求设计

	// 这里使用简化的实现：创建一个元数据文件指向父卷
	metadata := fmt.Sprintf(`{
	"parent": "%s",
	"parent_path": "%s",
	"created_at": "%s",
	"type": "diff"
}`, parentVol.GUID, parentVol.Path1, time.Now().Format(time.RFC3339))

	// 创建差分卷元数据文件
	metaPath := diffPath + ".meta"
	if err := os.WriteFile(metaPath, []byte(metadata), 0644); err != nil {
		return fmt.Errorf("创建元数据失败: %v", err)
	}

	// 创建实际的差分数据文件（初始为空）
	file, err := os.Create(diffPath)
	if err != nil {
		return fmt.Errorf("创建差分文件失败: %v", err)
	}
	defer file.Close()

	return nil
}

// MergeVolume 合并差分卷到父卷
func (vs *VolumeService) MergeVolume(volumeGUID string) error {
	// 获取卷信息
	var vol models.Volume
	if err := database.DB.Where("guid = ?", volumeGUID).First(&vol).Error; err != nil {
		return fmt.Errorf("卷不存在: %v", err)
	}

	// 检查是否为差分卷
	if vol.ParentGUID == "" {
		return fmt.Errorf("只能合并差分卷")
	}

	// 检查是否有工作站正在使用
	var count int64
	database.DB.Model(&models.Workstation{}).
		Where("volume_guid1 = ? AND online = 1", volumeGUID).
		Count(&count)
	if count > 0 {
		return fmt.Errorf("有%d个工作站正在使用该卷，无法合并", count)
	}

	// 更新卷状态为合并中
	database.DB.Model(&vol).Update("work_status", 2)

	// 执行合并操作（在后台执行）
	go vs.performMerge(&vol)

	return nil
}

// performMerge 执行实际的合并操作
func (vs *VolumeService) performMerge(vol *models.Volume) {
	defer func() {
		if r := recover(); r != nil {
			// 合并失败，恢复状态
			database.DB.Model(vol).Update("work_status", 4) // 异常状态
		}
	}()

	// 获取父卷
	var parentVol models.Volume
	if err := database.DB.Where("guid = ?", vol.ParentGUID).First(&parentVol).Error; err != nil {
		return
	}

	// 实际的合并逻辑：
	// 1. 读取差分卷的所有修改块
	// 2. 将修改块写入父卷
	// 3. 更新父卷的元数据
	// 4. 删除差分卷文件

	// 这里使用简化实现：直接合并文件
	if err := vs.mergeDiffToParent(vol.Path1, parentVol.Path1); err != nil {
		database.DB.Model(vol).Update("work_status", 4)
		return
	}

	// 删除差分卷文件和元数据
	os.Remove(vol.Path1)
	os.Remove(vol.Path1 + ".meta")

	// 从数据库删除差分卷记录
	database.DB.Delete(vol)

	// 更新父卷状态
	database.DB.Model(&parentVol).Update("work_status", 0)
}

// mergeDiffToParent 合并差分数据到父卷
func (vs *VolumeService) mergeDiffToParent(diffPath, parentPath string) error {
	// 实际实现需要根据卷格式进行块级合并
	// 这里仅作示例，真实场景需要：
	// 1. 解析差分卷的块映射表
	// 2. 按块读取差分数据
	// 3. 写入父卷对应位置
	// 4. 更新父卷元数据

	// 简化实现：追加方式
	diffData, err := os.ReadFile(diffPath)
	if err != nil {
		return err
	}

	// 如果差分数据不为空，追加到父卷
	if len(diffData) > 0 {
		f, err := os.OpenFile(parentPath, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		defer f.Close()

		if _, err := f.Write(diffData); err != nil {
			return err
		}
	}

	return nil
}

// MountVolume 挂载卷到服务器
func (vs *VolumeService) MountVolume(volumeGUID string) error {
	var vol models.Volume
	if err := database.DB.Where("guid = ?", volumeGUID).First(&vol).Error; err != nil {
		return fmt.Errorf("卷不存在: %v", err)
	}

	// 检查卷状态
	if vol.WorkStatus != 0 {
		return fmt.Errorf("卷状态异常，无法挂载")
	}

	// 创建挂载点
	mountPoint := filepath.Join("/mnt", "dlkit", vol.GUID)
	if err := os.MkdirAll(mountPoint, 0755); err != nil {
		return fmt.Errorf("创建挂载点失败: %v", err)
	}

	// 挂载卷（Linux环境下使用mount命令）
	// 在实际环境中，需要根据卷格式选择合适的挂载方式
	// 例如：mount -o loop /path/to/volume.img /mnt/point

	// Windows环境可能需要使用其他工具，如：
	// - diskpart
	// - PowerShell Mount-DiskImage

	// 这里仅记录挂载状态
	database.DB.Model(&vol).Update("work_status", 1)

	return nil
}

// UnmountVolume 卸载卷
func (vs *VolumeService) UnmountVolume(volumeGUID string) error {
	var vol models.Volume
	if err := database.DB.Where("guid = ?", volumeGUID).First(&vol).Error; err != nil {
		return fmt.Errorf("卷不存在: %v", err)
	}

	if vol.WorkStatus != 1 {
		return fmt.Errorf("卷未挂载")
	}

	// 卸载卷（Linux: umount /mnt/point）
	// 这里仅更新状态
	database.DB.Model(&vol).Update("work_status", 0)

	return nil
}

// ExportVolume 导出卷
func (vs *VolumeService) ExportVolume(volumeGUID, targetPath string) error {
	var vol models.Volume
	if err := database.DB.Where("guid = ?", volumeGUID).First(&vol).Error; err != nil {
		return fmt.Errorf("卷不存在: %v", err)
	}

	// 如果是差分卷，需要先合并
	if vol.ParentGUID != "" {
		return fmt.Errorf("请先合并差分卷后再导出")
	}

	// 复制卷文件
	if err := vs.copyFile(vol.Path1, targetPath); err != nil {
		return fmt.Errorf("导出失败: %v", err)
	}

	return nil
}

// ImportVolume 导入卷
func (vs *VolumeService) ImportVolume(sourcePath string, vol *models.Volume) error {
	// 验证源文件
	if _, err := os.Stat(sourcePath); os.IsNotExist(err) {
		return fmt.Errorf("源文件不存在: %s", sourcePath)
	}

	// 生成目标路径
	targetPath := vs.getVolumeFilePath(vol)

	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 复制文件
	if err := vs.copyFile(sourcePath, targetPath); err != nil {
		return fmt.Errorf("导入失败: %v", err)
	}

	// 获取文件大小
	fileInfo, err := os.Stat(targetPath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %v", err)
	}
	vol.Size1 = fileInfo.Size()
	vol.Path1 = targetPath

	return nil
}

// getVolumeFilePath 获取卷文件路径
func (vs *VolumeService) getVolumeFilePath(vol *models.Volume) string {
	// 按照类型和GUID组织目录结构
	typeDir := "system"
	switch vol.Type1 {
	case 2:
		typeDir = "game"
	case 3:
		typeDir = "virtual"
	}

	// volumes/scope_guid/type/volume_guid.vhd
	return filepath.Join(
		vs.basePath,
		vol.ScopeGUID,
		typeDir,
		vol.GUID+".vhd",
	)
}

// copyFile 复制文件
func (vs *VolumeService) copyFile(src, dst string) error {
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

	// 使用缓冲区复制，支持大文件
	buf := make([]byte, 1024*1024) // 1MB 缓冲区
	_, err = io.CopyBuffer(destFile, sourceFile, buf)
	return err
}

// GetVolumeTree 获取卷的树形结构
func (vs *VolumeService) GetVolumeTree(scopeGUID string, volumeType *int) ([]*models.Volume, error) {
	query := database.DB.Where("scope_guid = ?", scopeGUID)

	if volumeType != nil {
		query = query.Where("type1 = ?", *volumeType)
	}

	var volumes []models.Volume
	if err := query.Order("created_at ASC").Find(&volumes).Error; err != nil {
		return nil, err
	}

	// 构建树形结构
	return buildTree(volumes), nil
}

// buildTree 构建树形结构
func buildTree(volumes []models.Volume) []*models.Volume {
	volumeMap := make(map[string]*models.Volume)
	for i := range volumes {
		volumeMap[volumes[i].GUID] = &volumes[i]
		volumes[i].Children = []*models.Volume{}
	}

	var roots []*models.Volume
	for i := range volumes {
		vol := &volumes[i]
		if vol.ParentGUID == "" {
			roots = append(roots, vol)
		} else {
			if parent, ok := volumeMap[vol.ParentGUID]; ok {
				parent.Children = append(parent.Children, vol)
			}
		}
	}

	return roots
}

// CreateSuperDiffLayer 为超级模式创建差分层
func (vs *VolumeService) CreateSuperDiffLayer(volumeGUID string) (string, error) {
	// 获取卷信息
	var vol models.Volume
	if err := database.DB.Where("guid = ?", volumeGUID).First(&vol).Error; err != nil {
		return "", fmt.Errorf("卷不存在: %v", err)
	}

	// 创建超级模式差分层
	superDiff := &models.Volume{
		GUID:       common.GenerateGUID(),
		ParentGUID: volumeGUID,
		Name:       vol.Name + "_super",
		Type1:      vol.Type1,
		ScopeGUID:  vol.ScopeGUID,
		WorkStatus: 3, // 超管状态
	}

	// 创建差分卷文件
	diffPath := vs.getVolumeFilePath(superDiff)
	if err := vs.createDiffVolume(superDiff, diffPath); err != nil {
		return "", err
	}

	superDiff.Path1 = diffPath

	// 保存到数据库
	if err := database.DB.Create(superDiff).Error; err != nil {
		return "", err
	}

	// 更新原卷状态为超管
	database.DB.Model(&vol).Update("work_status", 3)

	return superDiff.GUID, nil
}

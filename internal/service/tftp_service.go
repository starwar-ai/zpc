package service

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pin/tftp"
)

// TFTPService TFTP服务
type TFTPService struct {
	rootDir string
}

// NewTFTPService 创建TFTP服务
func NewTFTPService(rootDir string) *TFTPService {
	// 确保根目录存在
	if err := os.MkdirAll(rootDir, 0755); err != nil {
		log.Printf("Warning: Failed to create TFTP root dir: %v", err)
	}
	return &TFTPService{
		rootDir: rootDir,
	}
}

// ReadHandler 处理读取请求
func (s *TFTPService) ReadHandler(filename string, rf io.ReaderFrom) error {
	// 清理文件名，移除可能的路径前缀
	cleanName := filepath.Clean(filename)
	
	// 移除开头的 / 或 \，防止绝对路径
	cleanName = strings.TrimLeft(cleanName, "/\\")
	
	// 再次防止路径穿越 (../../)
	if strings.Contains(cleanName, "..") {
		log.Printf("Invalid file path (path traversal attempt): %s", filename)
		return os.ErrPermission
	}

	fullPath := filepath.Join(s.rootDir, cleanName)
	
	// 打开文件
	file, err := os.Open(fullPath)
	if err != nil {
		log.Printf("Failed to open file %s: %v", fullPath, err)
		return err
	}
	defer file.Close()

	log.Printf("Serving TFTP file: %s", filename)

	// 传输文件
	n, err := rf.ReadFrom(file)
	if err != nil {
		log.Printf("Failed to transfer file %s: %v", filename, err)
		return err
	}

	log.Printf("Transferred %d bytes of %s", n, filename)
	return nil
}

// Start 启动TFTP服务
func (s *TFTPService) Start(port int) error {
	server := tftp.NewServer(s.ReadHandler, nil)
	server.SetTimeout(5 * time.Second)

	log.Printf("Starting TFTP server on port %d, root: %s", port, s.rootDir)
	return server.ListenAndServe(fmt.Sprintf(":%d", port))
}


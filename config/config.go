package config

import (
	"fmt"
	"os"
)

// Config 全局配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Cluster  ClusterConfig
	PXE      PXEConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string
	Port int
	Mode string // debug, release, test
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type     string // sqlite, mysql
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	FilePath string // SQLite文件路径
}

// ClusterConfig 集群配置
type ClusterConfig struct {
	Role       string // leader, follower
	LeaderAddr string
	SyncPort   int // 数据同步端口 7778
}

// PXEConfig PXE服务配置
type PXEConfig struct {
	Enable     bool
	DHCPPort   int
	TFTPPort   int
	ServerIP   string
	StartIP    string
	EndIP      string
	TFTPServer string
	TFTPRoot   string
	BootFile   string
}

// GlobalConfig 全局配置实例
var GlobalConfig = &Config{
	Server: ServerConfig{
		Host: "0.0.0.0",
		Port: 19911,
		Mode: "debug",
	},
	Database: DatabaseConfig{
		Type:     getEnv("DB_TYPE", "sqlite"),
		FilePath: getEnv("DB_FILE", "./dlkit.db"),
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnvInt("DB_PORT", 3306),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		DBName:   getEnv("DB_NAME", "dlkit_v2"),
	},
	Cluster: ClusterConfig{
		Role:       getEnv("CLUSTER_ROLE", "leader"),
		LeaderAddr: getEnv("LEADER_ADDR", ""),
		SyncPort:   getEnvInt("SYNC_PORT", 7778),
	},
	PXE: PXEConfig{
		Enable:     getEnvBool("PXE_ENABLE", false),
		DHCPPort:   getEnvInt("DHCP_PORT", 67),
		TFTPPort:   getEnvInt("TFTP_PORT", 69),
		ServerIP:   getEnv("PXE_SERVER_IP", "192.168.1.1"),
		StartIP:    getEnv("PXE_START_IP", "192.168.1.100"),
		EndIP:      getEnv("PXE_END_IP", "192.168.1.200"),
		TFTPServer: getEnv("TFTP_SERVER", "192.168.1.1"),
		TFTPRoot:   getEnv("TFTP_ROOT", "./boot"),
		BootFile:   getEnv("BOOT_FILE", "pxelinux.0"),
	},
}

// getEnv 获取环境变量,如果不存在返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取整数类型环境变量
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		fmt.Sscanf(value, "%d", &intValue)
		return intValue
	}
	return defaultValue
}

// getEnvBool 获取布尔类型环境变量
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

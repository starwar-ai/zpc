package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// WorkstationControlService 工作站控制服务
type WorkstationControlService struct {
	clientPort    int           // 工作站客户端端口
	timeout       time.Duration // 请求超时时间
	retryAttempts int           // 重试次数
}

// NewWorkstationControlService 创建工作站控制服务
func NewWorkstationControlService() *WorkstationControlService {
	return &WorkstationControlService{
		clientPort:    19912,            // 工作站客户端默认端口
		timeout:       10 * time.Second, // 10秒超时
		retryAttempts: 2,                // 重试2次
	}
}

// ControlCommand 控制命令
type ControlCommand struct {
	Action    string                 `json:"action"`    // 操作类型: shutdown, restart, hibernate
	Params    map[string]interface{} `json:"params"`    // 参数
	Timestamp int64                  `json:"timestamp"` // 时间戳
}

// ControlResponse 控制响应
type ControlResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 消息
	Error   string `json:"error"`   // 错误信息
}

// Shutdown 关机工作站
func (wcs *WorkstationControlService) Shutdown(ip string, force bool, delay int) error {
	if ip == "" {
		return fmt.Errorf("工作站IP地址为空")
	}

	// 构造关机命令
	cmd := ControlCommand{
		Action: "shutdown",
		Params: map[string]interface{}{
			"force": force, // 是否强制关机
			"delay": delay, // 延迟时间（秒）
		},
		Timestamp: time.Now().Unix(),
	}

	// 发送命令到工作站
	return wcs.sendCommand(ip, cmd)
}

// Restart 重启工作站
func (wcs *WorkstationControlService) Restart(ip string, force bool, delay int) error {
	if ip == "" {
		return fmt.Errorf("工作站IP地址为空")
	}

	// 构造重启命令
	cmd := ControlCommand{
		Action: "restart",
		Params: map[string]interface{}{
			"force": force, // 是否强制重启
			"delay": delay, // 延迟时间（秒）
		},
		Timestamp: time.Now().Unix(),
	}

	// 发送命令到工作站
	return wcs.sendCommand(ip, cmd)
}

// Hibernate 休眠工作站
func (wcs *WorkstationControlService) Hibernate(ip string) error {
	if ip == "" {
		return fmt.Errorf("工作站IP地址为空")
	}

	// 构造休眠命令
	cmd := ControlCommand{
		Action:    "hibernate",
		Params:    map[string]interface{}{},
		Timestamp: time.Now().Unix(),
	}

	// 发送命令到工作站
	return wcs.sendCommand(ip, cmd)
}

// sendCommand 发送命令到工作站
func (wcs *WorkstationControlService) sendCommand(ip string, cmd ControlCommand) error {
	// 构造请求URL
	url := fmt.Sprintf("http://%s:%d/api/control", ip, wcs.clientPort)

	// 序列化命令
	jsonData, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("序列化命令失败: %v", err)
	}

	// 发送HTTP请求（带重试）
	var lastErr error
	for attempt := 0; attempt <= wcs.retryAttempts; attempt++ {
		if attempt > 0 {
			log.Printf("重试第 %d 次发送命令到 %s", attempt, ip)
			time.Sleep(time.Second) // 重试前等待1秒
		}

		// 创建HTTP客户端
		client := &http.Client{
			Timeout: wcs.timeout,
		}

		// 发送POST请求
		resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("发送命令失败: %v", err)
			continue
		}

		// 读取响应
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("工作站返回错误状态码: %d", resp.StatusCode)
			continue
		}

		// 解析响应
		var response ControlResponse
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			lastErr = fmt.Errorf("解析响应失败: %v", err)
			continue
		}

		// 检查响应结果
		if !response.Success {
			return fmt.Errorf("命令执行失败: %s", response.Error)
		}

		log.Printf("成功发送 %s 命令到工作站 %s", cmd.Action, ip)
		return nil
	}

	// 所有重试都失败
	return fmt.Errorf("发送命令失败（已重试%d次）: %v", wcs.retryAttempts, lastErr)
}

// CheckOnline 检查工作站是否在线
func (wcs *WorkstationControlService) CheckOnline(ip string) bool {
	if ip == "" {
		return false
	}

	// 构造健康检查URL
	url := fmt.Sprintf("http://%s:%d/health", ip, wcs.clientPort)

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 3 * time.Second, // 健康检查超时3秒
	}

	// 发送GET请求
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// ShutdownBatch 批量关机
func (wcs *WorkstationControlService) ShutdownBatch(ipList []string, force bool, delay int) map[string]error {
	results := make(map[string]error)

	for _, ip := range ipList {
		err := wcs.Shutdown(ip, force, delay)
		results[ip] = err
	}

	return results
}

// RestartBatch 批量重启
func (wcs *WorkstationControlService) RestartBatch(ipList []string, force bool, delay int) map[string]error {
	results := make(map[string]error)

	for _, ip := range ipList {
		err := wcs.Restart(ip, force, delay)
		results[ip] = err
	}

	return results
}

// SetClientPort 设置工作站客户端端口
func (wcs *WorkstationControlService) SetClientPort(port int) {
	wcs.clientPort = port
}

// SetTimeout 设置请求超时时间
func (wcs *WorkstationControlService) SetTimeout(timeout time.Duration) {
	wcs.timeout = timeout
}

// SetRetryAttempts 设置重试次数
func (wcs *WorkstationControlService) SetRetryAttempts(attempts int) {
	wcs.retryAttempts = attempts
}

// ExecuteSystemCommand 执行系统命令（用于本地调试）
// 注意：这个方法仅用于开发环境测试，生产环境应该通过客户端agent
func (wcs *WorkstationControlService) ExecuteSystemCommand(action string, ip string) error {
	log.Printf("模拟发送 %s 命令到工作站 %s", action, ip)

	// 在实际生产环境中，这里应该：
	// 1. Linux: 使用 SSH 执行 "shutdown" 或 "reboot" 命令
	// 2. Windows: 使用 WMI/RPC 执行 "shutdown /s" 或 "shutdown /r" 命令
	// 3. 或者通过消息队列异步处理

	// 模拟命令执行
	switch action {
	case "shutdown":
		// 实际代码示例（需要SSH库）:
		// return executeSSH(ip, "sudo shutdown -h now")
		log.Printf("[模拟] 正在关机工作站 %s", ip)
	case "restart":
		// 实际代码示例:
		// return executeSSH(ip, "sudo reboot")
		log.Printf("[模拟] 正在重启工作站 %s", ip)
	case "hibernate":
		log.Printf("[模拟] 正在休眠工作站 %s", ip)
	default:
		return fmt.Errorf("不支持的命令: %s", action)
	}

	return nil
}

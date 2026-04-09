package utils

import (
	"fmt"
	"github.com/pkg/sftp"
	"go.uber.org/zap"
	"golang.org/x/crypto/ssh"
	"io"
	"modexcel/logs"
	"net"
	"os"
	"sync"
	"time"
)

type SftpClient struct {
	cfg        SftpConfig
	sftpClient *sftp.Client
	sshClient  *ssh.Client
	mu         sync.Mutex
}

type SftpConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	retry    int
}

func NewSftpClient(cfg SftpConfig) *SftpClient {
	return &SftpClient{
		cfg: cfg,
	}
}

// Close 打开链接
func (s *SftpClient) Close() {
	if s.sshClient != nil {
		_ = s.sftpClient.Close()
		_ = s.sshClient.Close()

		s.sshClient = nil
		s.sftpClient = nil
	}
	logs.Logger.Info("关闭SSH连接", zap.String("host", s.cfg.Host))
}

// dialConnectionLocked，ssh连接
func (s *SftpClient) dialConnectionLocked() error {
	config := &ssh.ClientConfig{
		User: s.cfg.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(s.cfg.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	client, err := ssh.Dial("tcp", net.JoinHostPort(s.cfg.Host, s.cfg.Port), config)
	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}
	sfptClient, err := sftp.NewClient(client)
	if err != nil {
		return fmt.Errorf("failed to Creat Sftp connection: %w", err)
	}
	s.sshClient = client
	s.sftpClient = sfptClient
	return nil
}

// DialConnection ssh 连接
func (s *SftpClient) DialConnection() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dialConnectionLocked()
}

// ensureConnLocked 确保已经链接上了
func (s *SftpClient) ensureConnLocked() error {
	if s.isAliveLocked() {
		return nil
	}
	return s.dialConnectionLocked()
}

// IsAliveLocked ssh链接探活，需要持有锁
func (s *SftpClient) isAliveLocked() bool {
	if s.sftpClient == nil || s.sshClient == nil {
		return false
	}
	_, _, err := s.sshClient.Conn.SendRequest("keepalive@openssh.com", true, nil)
	return err == nil
}

func (s *SftpClient) UploadFile(localPath, remotePath string) error {
	var lastErr error
	for i := 0; i < s.cfg.retry; i++ {
		if lastErr = s.uploadFileOnce(localPath, remotePath); lastErr == nil {
			return nil
		}
		time.Sleep(time.Second)
	}
	return lastErr
}

// UploadFileOnce 上传文件到服务器
func (s *SftpClient) uploadFileOnce(localPath, remotePath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureConnLocked(); err != nil {
		return fmt.Errorf("获取 SFTP 客户端失败: %w", err)
	}
	// 打开本地文件
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("打开本地文件失败: %w", err)
	}
	defer localFile.Close()

	// 创建远程文件
	remoteFile, err := s.sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("创建远程文件失败: %w", err)
	}
	defer remoteFile.Close()

	// 将本地文件内容拷贝到远程文件
	_, err = io.Copy(remoteFile, localFile)
	if err != nil {
		return fmt.Errorf("上传文件失败: %w", err)
	}
	return nil
}

// ExecRemoteShell 执行远程 shell 命令, 重试rt次，如果还是失败则返回最后的错误
func (s *SftpClient) ExecRemoteShell(command string) (string, error) {
	var lastErr error
	for i := 0; i < s.cfg.retry; i++ {
		output, err := s.execOnce(command)
		if err == nil {
			return string(output), nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("failed to run command after %d attempts: %w", s.cfg.retry, lastErr)
}

func (s *SftpClient) execOnce(command string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureConnLocked(); err != nil {
		return "", fmt.Errorf("failed to ensure connected: %s,%w", s.cfg.Host, err)
	}

	session, err := s.sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %s,%w", s.cfg.Host, err)
	}
	defer session.Close()
	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("failed to run command: %s,%w", command, err)
	}
	return string(output), nil
}

// ExecReloadConfig QA服重新加载配置
func (s *SftpClient) ExecReloadConfig() (string, error) {
	command := `su - qqdz -c "cd /home/qqdz/git/server;ps x | grep server | grep -v grep | awk '{print \$1}' | xargs kill -1"`
	return s.ExecRemoteShell(command)
}

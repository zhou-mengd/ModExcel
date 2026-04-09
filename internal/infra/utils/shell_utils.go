package utils

import (
	"fmt"
	"net"
	"sync"

	"golang.org/x/crypto/ssh"
)

type SSHClientConfig struct {
	Host     string
	User     string
	Password string
	rt       int
}

type SSHClient struct {
	cfg    SSHClientConfig
	client *ssh.Client
	mu     sync.Mutex
}

func NewShellClient(cfg SSHClientConfig) *SSHClient {
	return &SSHClient{
		cfg: cfg,
	}
}

// Dial 连接远程服务器

// dialLocked 连接远程服务器
func (s *SSHClient) dialLocked() error {
	if s.client != nil {
		return nil
	}

	config := &ssh.ClientConfig{
		User: s.cfg.User,
		Auth: []ssh.AuthMethod{
			ssh.Password(s.cfg.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	client, err := ssh.Dial("tcp", net.JoinHostPort(s.cfg.Host, "22"), config)
	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}
	s.client = client
	return nil
}

// ensureConnected 确保连接已建立,如果未建立则连接,如果已建立则发送keepalive请求,使用前需要先加锁
func (s *SSHClient) ensureConnectedLocked() error {
	if s.client == nil {
		return s.dialLocked()
	}
	_, _, err := s.client.Conn.SendRequest("keepalive@openssh.com", true, nil)
	if err != nil {
		s.client.Close()
		s.client = nil
		return s.dialLocked()
	}
	return nil
}

// Close 关闭连接
func (s *SSHClient) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client == nil {
		return nil
	}
	s.client.Close()
	s.client = nil
	return nil
}

// reconnectLocked 重新连接远程服务器，关闭旧连接
func (s *SSHClient) reconnect() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client != nil {
		_ = s.client.Close()
		s.client = nil
	}
	return s.dialLocked()
}

// ExecRemoteShell 执行远程 shell 命令, 重试rt次，如果还是失败则返回最后的错误
func (s *SSHClient) ExecRemoteShell(command string) (string, error) {
	var lastErr error
	for i := 0; i < s.cfg.rt; i++ {
		output, err := s.execOnce(command)
		_ = s.reconnect()
		if err == nil {
			return string(output), nil
		}
		lastErr = err
	}
	return "", fmt.Errorf("failed to run command after %d attempts: %w", s.cfg.rt, lastErr)
}

func (s *SSHClient) execOnce(command string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensureConnectedLocked(); err != nil {
		return "", fmt.Errorf("failed to ensure connected: %w", err)
	}

	session, err := s.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()
	output, err := session.CombinedOutput(command)
	if err != nil {
		return "", fmt.Errorf("failed to run command: %w", err)
	}
	return string(output), nil
}

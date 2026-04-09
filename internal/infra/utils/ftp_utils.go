package utils

import (
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/jlaffaye/ftp"
)

// FtpConfig 用于创建 FTP 连接。
// Address 建议使用 "host:port" 形式，例如 "192.168.1.10:21"。
type FtpConfig struct {
	Address  string
	Username string
	Password string

	// DialTimeout 控制控制连接拨号超时；不填则使用 ftp 库默认值。
	DialTimeout time.Duration

	// ShutTimeout 控制数据连接关闭状态等待超时；不填则使用 ftp 库默认值。
	ShutTimeout time.Duration

	// PassiveMode 为 true 时禁用 EPSV，改用 PASV（部分网络/服务器兼容性更好）。
	PassiveMode bool

	// Retry 次数：执行一次操作时，若连接异常可重连并重试。
	// 最低建议为 1（即最多重连一次并重试一次）。
	Retry int
}

// FtpClient 是一个轻量 FTP 工具封装：负责 Dial/Login、自动重连、上传/下载。
// 注意：单个连接不可并发使用，FtpClient 内部会用互斥锁串行化对连接的访问。
type FtpClient struct {
	cfg FtpConfig

	mu   sync.Mutex
	conn *ftp.ServerConn
}

func NewFtpClient(cfg FtpConfig) *FtpClient {
	if cfg.Retry < 1 {
		cfg.Retry = 1
	}
	return &FtpClient{cfg: cfg}
}

func (c *FtpClient) dialAndLoginLocked() error {
	opts := make([]ftp.DialOption, 0, 4)
	if c.cfg.DialTimeout > 0 {
		opts = append(opts, ftp.DialWithTimeout(c.cfg.DialTimeout))
	}
	if c.cfg.ShutTimeout > 0 {
		opts = append(opts, ftp.DialWithShutTimeout(c.cfg.ShutTimeout))
	}
	if c.cfg.PassiveMode {
		opts = append(opts, ftp.DialWithDisabledEPSV(true))
	}

	conn, err := ftp.Dial(c.cfg.Address, opts...)
	if err != nil {
		return err
	}
	if err := conn.Login(c.cfg.Username, c.cfg.Password); err != nil {
		_ = conn.Quit()
		return err
	}

	c.conn = conn
	return nil
}

// ensureConnectedLocked 确保 conn 可用；要求调用方已经持有 c.mu。
func (c *FtpClient) ensureConnectedLocked() error {
	if c.conn == nil {
		return c.dialAndLoginLocked()
	}
	// 用 NOOP 探测连接是否还活着；失败则重连。
	if err := c.conn.NoOp(); err != nil {
		_ = c.conn.Quit()
		c.conn = nil
		return c.dialAndLoginLocked()
	}
	return nil
}

// Close 关闭连接。
func (c *FtpClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	return err
}

// UploadFile 将本地文件上传到 FTP 的 remotePath（remotePath 建议包含文件名，使用 "/" 分隔）。
func (c *FtpClient) UploadFile(localPath, remotePath string) error {
	var lastErr error
	for attempt := 1; attempt <= c.cfg.Retry; attempt++ {
		if err := c.doUploadOnce(localPath, remotePath); err == nil {
			return nil
		} else {
			lastErr = err
			// 失败后尝试重连再来一次（下轮会触发 ensureConnectedLocked 重建连接）。
			_ = c.reconnect()
		}
	}
	return lastErr
}

func (c *FtpClient) doUploadOnce(localPath, remotePath string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return fmt.Errorf("ftp upload: connect failed: %w", err)
	}

	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("ftp upload: open local file failed: %w", err)
	}
	defer f.Close()

	if err := c.conn.Stor(remotePath, f); err != nil {
		return fmt.Errorf("ftp upload: stor failed: %w", err)
	}
	return nil
}

// RenameFile 将远端文件重命名：from -> to
func (c *FtpClient) RenameFile(from, to string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return fmt.Errorf("ftp rename: connect failed: %w", err)
	}

	return c.conn.Rename(from, to)
}

// DeleteFile 删除远端文件（文件不存在时由 FTP 服务端决定返回行为；调用方自行处理错误）。
func (c *FtpClient) DeleteFile(remotePath string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return fmt.Errorf("ftp delete: connect failed: %w", err)
	}

	return c.conn.Delete(remotePath)
}

// UploadFileAtomic 以“临时文件 + 重命名”的方式上传，避免同名导致的不确定性。
//
// 流程：
// 1) 将 localPath 上传到 remotePath 的同目录临时文件（唯一命名）
// 2) 上传完成后，Rename 临时文件为 remotePath
// 3) 如果 Rename 因远端已存在而失败：
//   - allowReplace=true：先 DeleteFile(remotePath) 再 Rename
//   - allowReplace=false：直接返回错误
func (c *FtpClient) UploadFileAtomic(localPath, remotePath string, allowReplace bool) error {
	var lastErr error
	for attempt := 1; attempt <= c.cfg.Retry; attempt++ {
		if err := c.doUploadFileAtomicOnce(localPath, remotePath, allowReplace); err == nil {
			return nil
		} else {
			lastErr = err
			_ = c.reconnect()
		}
	}
	return lastErr
}

func (c *FtpClient) doUploadFileAtomicOnce(localPath, remotePath string, allowReplace bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return fmt.Errorf("ftp upload atomic: connect failed: %w", err)
	}

	remotePath = strings.ReplaceAll(remotePath, "\\", "/")
	remoteDir := path.Dir(remotePath)
	remoteBase := path.Base(remotePath)
	tmpName := fmt.Sprintf("%s.__tmp_%d", remoteBase, time.Now().UnixNano())
	tmpPath := path.Join(remoteDir, tmpName)

	// 1) 上传到临时文件
	f, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("ftp upload atomic: open local file failed: %w", err)
	}
	defer f.Close()

	if err := c.conn.Stor(tmpPath, f); err != nil {
		return fmt.Errorf("ftp upload atomic: stor tmp failed: %w", err)
	}

	// 2) 重命名到目标文件名
	if err := c.conn.Rename(tmpPath, remotePath); err != nil {
		if !allowReplace {
			_ = c.conn.Delete(tmpPath) // best effort
			return fmt.Errorf("ftp upload atomic: rename failed: %w", err)
		}

		// allowReplace=true：先删除旧文件，再 rename
		_ = c.conn.Delete(remotePath) // best effort
		if err2 := c.conn.Rename(tmpPath, remotePath); err2 != nil {
			_ = c.conn.Delete(tmpPath) // best effort
			return fmt.Errorf("ftp upload atomic: rename after delete failed: renameErr=%v, retryErr=%w", err, err2)
		}
	}

	// 3) 临时文件一般会在 rename 后不存在，这里只做 best effort 清理
	_ = c.conn.Delete(tmpPath)
	return nil
}

// DownloadFile 将 remotePath 下载到本地 localPath。
func (c *FtpClient) DownloadFile(remotePath, localPath string) error {
	var lastErr error
	for attempt := 1; attempt <= c.cfg.Retry; attempt++ {
		if err := c.doDownloadOnce(remotePath, localPath); err == nil {
			return nil
		} else {
			lastErr = err
			_ = c.reconnect()
		}
	}
	return lastErr
}

func (c *FtpClient) doDownloadOnce(remotePath, localPath string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return fmt.Errorf("ftp download: connect failed: %w", err)
	}

	// 本地文件覆盖写入。
	f, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("ftp download: create local file failed: %w", err)
	}
	defer f.Close()

	resp, err := c.conn.Retr(remotePath)
	if err != nil {
		return fmt.Errorf("ftp download: retr failed: %w", err)
	}
	defer resp.Close()

	if _, err := io.Copy(f, resp); err != nil {
		return fmt.Errorf("ftp download: copy failed: %w", err)
	}
	return nil
}

func (c *FtpClient) reconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reconnectLocked()
}

// reconnectLocked 要求调用方已持有 c.mu。
func (c *FtpClient) reconnectLocked() error {
	if c.conn != nil {
		_ = c.conn.Quit()
	}
	c.conn = nil
	return c.dialAndLoginLocked()
}

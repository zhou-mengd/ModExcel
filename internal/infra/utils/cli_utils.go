package utils

import (
	"context"
	"fmt"
	"go.uber.org/zap"
	"modexcel/config"
	"modexcel/logs"
	"os/exec"
	"time"
)

// GenerateBytes 将文件编译成bytes文件
func GenerateBytes(rootPath, destPath string) error {
	// 定时 1minute
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*60)
	defer cancel()
	cmd := exec.CommandContext(ctx, config.GlobalConfig.Excel.ByteExePath,
		"-folder", rootPath,
		"-data_out", destPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			logs.Logger.Info("[GenerateBytes] outtime 1 minutes", zap.String("cmd", cmd.String()), zap.Error(err))
		}
		return fmt.Errorf("[GenerateBytes] failed: out=%s, err=%w", string(output), err)
	}
	logs.Logger.Info("[GenerateBytes] Success", zap.String("dir", destPath))
	return nil
}

// 更新excel配置
func SvnUpdate(path string) error {
	// 1) 清理锁/中断状态
	if err := runSvn(path, "cleanup",
		"--username", config.GlobalConfig.Svn.User,
		"--password", config.GlobalConfig.Svn.PassWord,
		"--no-auth-cache",
		".",
	); err != nil {
		return err
	}

	// 2) 回滚本地修改（递归）
	if err := runSvn(path, "revert", "-R",
		"--username", config.GlobalConfig.Svn.User,
		"--password", config.GlobalConfig.Svn.PassWord,
		"--no-auth-cache",
		".",
	); err != nil {
		return err
	}

	// 3) 强制更新
	if err := runSvn(path, "up", "--force",
		"--username", config.GlobalConfig.Svn.User,
		"--password", config.GlobalConfig.Svn.PassWord,
		"--no-auth-cache",
		".",
	); err != nil {
		return err
	}

	logs.Logger.Info("[SvnUpdate] success", zap.String("dir", path))
	return nil
}

func runSvn(path string, args ...string) error {
	// 注意：exec.Command 不能把整段子命令当成一个参数，否则 svn 会把它当作未知参数解析。
	cmd := exec.Command("svn", args...)
	cmd.Dir = path
	output, err := cmd.CombinedOutput() // 兼容抓 stderr，便于定位 svn 真实错误
	if err != nil {
		// 不要把明文密码打印到日志里
		redactedArgs := make([]string, 0, len(args))
		for i := 0; i < len(args); i++ {
			if args[i] == "--password" && i+1 < len(args) {
				redactedArgs = append(redactedArgs, args[i], "******")
				i++
				continue
			}
			redactedArgs = append(redactedArgs, args[i])
		}
		return fmt.Errorf("[SvnUpdate] svn %v failed: out=%s, err=%w", redactedArgs, string(output), err)
	}
	return nil
}

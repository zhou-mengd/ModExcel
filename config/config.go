package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Config struct {
	Server       ServerConfig `mapstructure:"server"`
	Excel        ExcelConfig  `mapstructure:"excel"`
	Mongo        MongoConfig  `mapstructure:"mongo"`
	Log          LogConfig    `mapstructure:"log"`
	RemoteServer RemoteServer `mapstructure:"remote_server"`
	Svn          SVNConfig    `mapstructure:"svn"`
	Gin          GinConfig    `mapstructure:"gin"`
}

type GinConfig struct {
	RunMode string `mapstructure:"run_mode"`
}

type SVNConfig struct {
	User     string `mapstructure:"user"`
	PassWord string `mapstructure:"password"`
}

type RemoteServer struct {
	ListPath string `mapstructure:"json_file"`
	User     string `mapstructure:"user"`
	PassWord string `mapstructure:"password"`
	Port     string `mapstructure:"port"`
}

type ServerConfig struct {
	Port       string `mapstructure:"port"`
	QueueSize  int    `mapstructure:"queue_size"`
	Goroutines int    `mapstructure:"goroutines"`
}

type ExcelConfig struct {
	RootPath    string `mapstructure:"root_path"`
	TempPath    string `mapstructure:"temp_path"`
	RemotePath  string `mapstructure:"remote_path"`
	ByteExePath string `mapstructur:"byte_exe_path"`
}

type LogConfig struct {
	FileName   string `mapstructure:"file_name"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"` // 保留文件数
	MaxAge     int    `mapstructure:"max_age"`     // 保留天数
	Compress   bool   `mapstructure:"compress"`    // 是否压缩
	MinLevel   string `mapstructure:"min_level"`
}

type MongoConfig struct {
	Host          string `mapstructure:"host"`
	Port          int    `mapstructure:"port"`
	ExcelDb       string `mapstructure:"excel_db"`
	ExcelHeaderDb string `mapstructure:"excel_header_db"`
	Username      string `mapstructure:"user"`
	Password      string `mapstructure:"password"`
}

var GlobalConfig *Config

func InitConfig(Fn func(...interface{}), Var ...interface{}) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("E:/GoProject/ModExcel/config")

	err := v.ReadInConfig()
	if err != nil {
		log.Fatal("read config failed:", err)
	}
	v.WatchConfig()
	v.OnConfigChange(func(in fsnotify.Event) {
		if Fn != nil {
			Fn(Var)
		}
	})
	var conf Config

	err = v.Unmarshal(&conf)
	if err != nil {
		log.Fatal("unmarshal config failed:", err)
	}

	GlobalConfig = &conf
	log.Println(*GlobalConfig)
}

type ServerList struct {
	Servers []ServerEntity `from:"servers" json:"servers" binding:"required"`
	Total   int            `form:"total" json:"total" binding:"required"`
}
type ServerEntity struct {
	Name string `json:"name" form:"name" binding:"required"`
	Host string `json:"host" form:"host" binding:"required"`
}

func GetServerList() (*ServerList, error) {
	var retServerList = &ServerList{}
	filePath := GlobalConfig.RemoteServer.ListPath
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("[ListServer] 打开文件失败:%w", err)
	}
	defer f.Close()

	// 读取文件内容
	buf := make([]byte, 1024)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("[ListServer] 读取文件失败:%w", err)
	}

	// 处理空文件
	if n == 0 {
		retServerList.Servers = []ServerEntity{}
		retServerList.Total = 0
		data, _ := json.MarshalIndent(retServerList, "", "  ")
		f.Write(data)
		return retServerList, nil
	}
	if err := json.Unmarshal(buf[:n], retServerList); err != nil {
		return nil, fmt.Errorf("[ListServer] 解析文件失败:%w", err)
	}
	return retServerList, nil
}

func UpdateAllServer(list *ServerList) error {
	filePath := GlobalConfig.RemoteServer.ListPath
	f, err := os.OpenFile(filePath, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("[ListServer] 打开文件失败:%w", err)
	}
	defer f.Close()
	data, _ := json.MarshalIndent(list, "", "  ")
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("[ListServer] 写入文件失败:%w", err)
	}
	return nil
}

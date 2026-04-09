# ModExcel

ModExcel 是一个功能强大的 Excel 文件远程修改工具，提供一套完整的 RESTful API 接口。它支持批量修改 Excel 内容、任务管理、模板保存，并能与远程服务器（通过 FTP/SFTP/SVN）进行文件同步和管理。

## **核心功能**

- **Excel 内容修改**: 支持通过 API 批量更新 Excel 工作表中的单元格内容。
- **任务管理**: 创建 Excel 修改任务，并实时跟踪任务的执行状态。
- **模板系统**: 保存常用的修改操作为模板，方便后续一键加载并执行。
- **服务器管理**: 支持配置和同步远程服务器列表，用于远程文件交互。
- **历史记录**: 自动记录最近的修改操作，支持查看和删除历史。
- **Swagger 文档**: 内置 Swagger UI，方便开发者在线查看和测试 API。
- **远程文件同步**: 支持与 SVN 仓库或 FTP/SFTP 服务器进行文件同步。

## **技术栈**

- **语言**: [Go 1.22+](https://golang.org/)
- **Web 框架**: [Gin](https://github.com/gin-gonic/gin)
- **Excel 处理**: [Excelize](https://github.com/xuri/excelize)
- **数据库**: [MongoDB](https://www.mongodb.com/) (用于存储任务、模板和历史记录)
- **配置管理**: [Viper](https://github.com/spf13/viper)
- **日志**: [Zap](https://github.com/uber-go/zap) + [Lumberjack](https://github.com/natefinch/lumberjack)
- **文档**: [Swaggo (Swagger)](https://github.com/swaggo/swag)
- **ID 生成**: [Snowflake](https://github.com/bwmarrin/snowflake)

## **项目结构**

```text
.
├── cmd/main/           # 程序入口 (main.go)
├── config/             # 配置解析与管理 (config.yaml, config.go)
├── docs/               # Swagger API 文档
├── internal/           # 内部逻辑
│   ├── app/            # 应用启动封装
│   ├── http/           # HTTP 路由、控制器与中间件
│   ├── service/        # 核心业务逻辑
│   ├── model/          # 数据结构 (DTOs, Entities)
│   ├── infra/          # 基础设施层 (Database, Queue, Utils)
│   └── lock/           # 分布式锁/并发控制
├── logs/               # 日志配置
├── vendor/             # 项目依赖
└── serverList.json     # 远程服务器列表配置
```

## **快速开始**

### **1. 准备工作**

- 安装 Go 1.22 或更高版本。
- 安装并运行 MongoDB 服务。
- 确保有访问远程 Excel 文件（如 SVN/FTP）的权限。

### **2. 配置**

编辑 `config/config.yaml` 文件，根据你的环境修改以下配置：

- `server.port`: 服务运行端口。
- `mongo`: MongoDB 的连接地址、库名和认证信息。
- `excel`: Excel 根路径、临时路径及 `gexcel.exe` 路径。
- `remote_server`: `serverList.json` 路径及远程服务器 SSH 认证信息。
- `svn`: SVN 认证信息（如果需要）。

### **3. 运行**

在项目根目录下运行：

```bash
go run cmd/main/main.go
```

服务启动后，默认监听在 `8081` 端口。

### **4. 查看 API 文档**

访问浏览器：
`http://localhost:8081/swagger/index.html`

## **主要 API 接口**

- **服务器**: `/api/v1/servers` (获取、同步服务器列表)
- **Excel**: `/api/v1/excels` (获取文件列表、读取/批量更新内容)
- **模板**: `/api/v1/templates` (保存、获取、删除修改模板)
- **任务**: `/api/v1/tasks` (加载模板创建任务、查看任务状态)
- **历史**: `/api/v1/history` (查看修改历史)

## **贡献指南**

欢迎提交 Pull Request 或报告 Issue。在提交代码前，请确保已运行测试并遵循项目的代码规范。

## **开源协议**

[Apache 2.0](LICENSE)

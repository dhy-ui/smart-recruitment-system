# 智能招聘系统

> 项目于 2026.05—2026.06 在 WPS 校企课程内部 GitLab 完成开发与提交，2026.08 完成敏感配置清理、依赖整理并迁移到 GitHub 公开展示；历史提交保留原作者与原始时间。

## 项目简介

基于 gRPC 两层服务架构的智能招聘系统，包含 HR 管理端和候选人用户端两套独立前端，后端采用 Web 网关层 + Logic 业务层的微服务架构，通过 gRPC 进行跨服务通信。

## 技术栈

| 层级 | 技术 |
|------|------|
| HR 前端 | Vue 3 + Vite + Element Plus + Vue Router |
| 候选人前端 | Vue 3 + Vite + Element Plus + Vue Router |
| Web 网关层 | Go + Gin + JWT |
| Logic 业务层 | Go + gRPC + GORM + Eino AI |
| 数据库 | MySQL 8.0 |
| 文件存储 | 阿里云 OSS（私有 Bucket） |
| AI 对话 | Eino 框架 + 豆包大模型 |

## 项目亮点

1. **严格的两层 gRPC 架构**：Web 层仅负责 HTTP 接收、JWT 鉴权、参数校验，所有业务逻辑通过 gRPC 远程调用 Logic 服务
2. **JWT 统一鉴权**：登录签发 Token，中间件统一校验，角色权限精细控制
3. **私有 OSS 安全上传**：签名 URL 直传，本地不缓存文件，文件格式严格校验
4. **AI 智能问答**：基于 Eino 框架，联动 MySQL 真实业务数据，支持投递统计、候选人筛选等
5. **对话持久化**：AI 对话自动存入数据库，页面刷新后自动加载历史上下文
6. **权限隔离**：HR 仅能管理自己创建的岗位，候选人投递前强制校验资料完整性

## 环境要求

- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- 阿里云 OSS 账号（私有 Bucket）

## 项目结构

```
├── hr-frontend/          # HR 管理端前端
├── user-frontend/        # 候选人用户端前端
├── web-gin-service/      # Web Gin 网关服务
├── logic-grpc-service/   # Logic gRPC 业务服务
├── api.md                # 接口文档
├── db.md                 # 数据库设计文档
└── README.md             # 本文件
```

## 部署启动步骤

### 1. 数据库配置

```sql
-- 创建数据库
CREATE DATABASE IF NOT EXISTS recruitment_system DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

服务启动时会自动建表（GORM AutoMigrate）。

### 2. 配置 Logic 服务

复制 `logic-grpc-service/config.example.json` 为 `logic-grpc-service/config.json`，再填写本地配置：

```json
{
  "server": { "port": ":9001" },
  "database": {
    "dsn": "root:你的密码@tcp(127.0.0.1:3306)/recruitment_system?charset=utf8mb4&parseTime=True&loc=Local"
  },
  "oss": {
    "endpoint": "oss-cn-hangzhou.aliyuncs.com",
    "access_key_id": "你的AccessKeyID",
    "access_key_secret": "你的AccessKeySecret",
    "bucket_name": "你的BucketName",
    "region": "cn-hangzhou"
  },
  "ai": {
    "api_key": "你的AI API Key",
    "model": "doubao-pro-32k",
    "base_url": "https://ark.cn-beijing.volces.com/api/v3"
  },
  "jwt": {
    "secret": "修改为你的JWT密钥",
    "expire": 24
  }
}
```

### 3. 配置 Web 服务

复制 `web-gin-service/config.example.json` 为 `web-gin-service/config.json`，并保持 JWT 密钥与 Logic 服务一致：

```json
{
  "server": { "port": ":8080" },
  "grpc": { "logic_addr": "127.0.0.1:9001" },
  "jwt": { "secret": "与Logic服务保持一致的JWT密钥" }
}
```

### 4. 启动服务（按顺序）

**Windows PowerShell:**

```powershell
# 1. 启动 Logic gRPC 服务（终端1）
cd logic-grpc-service
go mod tidy
go run main.go

# 2. 启动 Web Gin 网关服务（终端2）
cd web-gin-service
go mod tidy
go run main.go

# 3. 启动 HR 管理端前端（终端3）
cd hr-frontend
npm install
npm run dev

# 4. 启动候选人用户端前端（终端4）
cd user-frontend
npm install
npm run dev
```

**Linux/Mac:**

```bash
# 1. 启动 Logic gRPC 服务
cd logic-grpc-service && go mod tidy && go run main.go

# 2. 启动 Web Gin 网关服务（新终端）
cd web-gin-service && go mod tidy && go run main.go

# 3. 启动 HR 管理端前端（新终端）
cd hr-frontend && npm install && npm run dev

# 4. 启动候选人用户端前端（新终端）
cd user-frontend && npm install && npm run dev
```

### 5. 访问地址

- HR 管理端：http://localhost:5173
- 候选人端：http://localhost:5174（Vite 自动分配端口）
- Web API：http://localhost:8080
- Logic gRPC：127.0.0.1:9001

## OSS 配置说明

1. 登录阿里云 OSS 控制台
2. 创建 Bucket，**读写权限设为私有**
3. 关闭匿名访问和公开读权限
4. 获取 AccessKey ID 和 Secret，填入 `logic-grpc-service/config.json`
5. 密钥文件已加入 `.gitignore`，不会提交到仓库

## gRPC 调用说明

Web 服务与 Logic 服务之间通过 gRPC 进行远程调用：

- 通信协议：gRPC + JSON 编解码
- 服务端口：Logic 服务监听 9001 端口
- 服务注册：UserService、JobService、ProfileService、ApplicationService、OSSService、ChatService
- 调用方式：Web 层通过 gRPC Client 发起远程调用，禁止本地函数直连

## AI 对话功能说明

- 基于 Eino 框架的 Chat 组件
- HR 输入自然语言 → 后端查询 MySQL 真实数据 → 拼接上下文 → 调用大模型 → 返回回答
- 支持查询：投递总数、岗位投递统计、候选人筛选、岗位热度等
- 对话历史自动持久化到 MySQL，绑定 HR 账号 ID

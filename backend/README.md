# 后端服务 (Gin Framework)

## 🏗️ 技术架构

### 核心组件
- **Web框架**: Gin v1.11.0
- **数据库**: PostgreSQL + GORM v1.31.1
- **缓存**: Redis v9.7.3 (可选) / PostgreSQL UNLOGGED表
- **认证**: JWT (golang-jwt/jwt/v5)
- **日志**: Go标准库 slog
- **密码加密**: bcrypt

### 项目结构
```
backend/
├── cmd/server/           # 应用入口点
│   └── main.go          # 主函数
├── internal/             # 内部业务逻辑 (不可被外部包导入)
│   ├── config/          # 配置管理
│   ├── database/        # 数据库连接和初始化
│   ├── handler/         # HTTP请求处理器
│   ├── middleware/      # Gin中间件
│   ├── model/           # 数据库模型
│   ├── router/          # 路由配置
│   └── service/         # 业务逻辑层
├── migrations/          # 数据库迁移脚本
├── pkg/                 # 可重用的工具包
│   ├── jwt/            # JWT工具
│   ├── logger/         # 日志工具
│   └── utils/          # 通用工具函数
├── run.sh              # 启动脚本
└── init-db.sh          # 数据库初始化脚本
```

## 🔧 本地开发

### 环境配置
1. **安装依赖**:
   ```bash
   go mod tidy
   ```

2. **配置环境变量**:
   复制 `.env.example` 到 `.env` 并修改配置:
   ```bash
   cp .env.example .env
   ```

3. **数据库初始化**:
   ```bash
   ./init-db.sh
   ```

### 开发命令
```bash
# 编译应用
go build -o shortlink-backend ./cmd/server

# 直接运行
go run ./cmd/server --server

# 初始化数据库
go run ./cmd/server --init-db

# 启动服务 (使用脚本)
./run.sh
```

### API设计规范

#### 统一响应格式
```json
// 成功响应
{
  "code": 200,
  "message": "success",
  "data": {}
}

// 错误响应
{
  "code": 400,
  "message": "错误描述",
  "error": "详细错误信息"
}
```

#### 权限分级
- **公共接口**: `/api/auth/*` (无需认证)
- **认证接口**: `/api/*` (需要JWT认证)
- **管理员接口**: `/api/admin/*` (需要admin权限)
- **组管理员接口**: `/api/group-admin/*` (需要group_admin权限)

#### RESTful 规范
- 使用复数名词: `/users`, `/links`, `/domains`
- HTTP方法语义化:
  - GET: 获取资源
  - POST: 创建资源
  - PUT: 更新资源
  - DELETE: 删除资源

## 🧪 测试

### 单元测试
```bash
# 运行所有测试
go test ./...

# 运行特定包测试
go test ./internal/service/...
```

### 性能优化
- **数据库连接池**: 默认配置适用于开发，生产环境需调整
- **缓存策略**: Redis缓存访问计数，提升性能
- **索引优化**: 关键查询字段已添加索引

## 🚀 部署

### 生产构建
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o shortlink-backend ./cmd/server
```

### Docker部署
```dockerfile
FROM golang:1.21-alpine AS builder
# ... 构建步骤 ...

FROM alpine:latest
# ... 运行步骤 ...
```

## 📊 监控与日志

- **日志格式**: JSON格式，便于日志收集
- **日志级别**: 支持 debug, info, warn, error
- **性能监控**: 集成Prometheus指标 (待实现)

## 🔒 安全考虑

- **JWT密钥**: 必须在生产环境设置强随机密钥
- **密码安全**: 使用bcrypt加密，成本因子为12
- **SQL注入**: 使用GORM参数化查询，防止注入
- **XSS防护**: 前端负责输出编码，后端验证输入

## 📈 性能调优建议

### 数据库连接池
在 `config.yaml` 中配置:
```yaml
database:
  max_open_conns: 100    # 最大打开连接数
  max_idle_conns: 10     # 最大空闲连接数
  conn_max_lifetime: 3600 # 连接最大生命周期(秒)
```

### Redis缓存
启用Redis可显著提升访问统计性能:
```yaml
redis:
  enabled: true
  addr: "localhost:6379"
  password: ""
  db: 0
```

## 📚 API文档

Swagger文档可通过以下方式访问:
- 开发环境: `http://localhost:8080/swagger/index.html`
- 生产环境: 需要手动部署Swagger UI

> 注意: Swagger集成目前处于待完善状态

## 🤝 贡献指南

1. **代码风格**: 遵循Go官方格式化标准 (`go fmt`)
2. **提交信息**: 使用语义化提交信息
3. **测试覆盖**: 新功能必须包含单元测试
4. **文档更新**: 修改API时同步更新Swagger注释
# Gin-Vue-Demo - 短链管理系统

一个完整的短链管理系统，采用前后端分离架构，后端使用 Go + Gin + GORM，前端使用 Vue 3 + TypeScript + Element Plus。

## ✨ 核心功能

### 👥 用户与权限管理
- **多级权限系统**：系统管理员、组管理员、普通用户
- **用户组管理**：支持多用户组，每个组独立管理短链
- **用户管理**：完整的用户CRUD操作，支持激活/禁用状态

### 🔗 短链管理
- **短链创建**：自定义短码或自动生成
- **批量管理**：支持批量创建、编辑、删除短链
- **域名绑定**：支持多域名配置，可为不同组分配专属域名
- **过期设置**：支持设置短链过期时间
- **访问统计**：实时统计访问量，支持按时间范围筛选

### 📊 统计分析
- **实时数据**：实时监控短链访问情况
- **多维分析**：按时间、地域、设备等多维度统计
- **可视化图表**：直观展示访问趋势和分布

### 🏢 组织管理
- **组管理**：创建和管理用户组，分配专属域名
- **组内权限**：组管理员可管理本组用户和短链
- **跨组隔离**：不同组的数据完全隔离

## 🏗️ 技术架构

### 后端技术栈
- **Go 1.21+**: 高性能后端语言
- **Gin**: 轻量级Web框架
- **GORM**: ORM框架，支持PostgreSQL
- **PostgreSQL**: 主数据库，存储业务数据
- **Redis**: 可选缓存层，提升性能
- **JWT**: 无状态身份认证
- **slog**: 结构化日志记录

### 前端技术栈
- **Vue 3**: 组合式API，TypeScript支持
- **Element Plus**: UI组件库
- **Pinia**: 状态管理
- **Axios**: HTTP客户端
- **Vite**: 构建工具和开发服务器
- **Vue Router**: 路由管理

## 📁 项目结构

```
gin-vue-demo/
├── backend/                 # Go后端服务
│   ├── cmd/server/         # 应用入口点
│   ├── internal/           # 内部包（不对外暴露）
│   │   ├── config/         # 配置管理
│   │   ├── database/       # 数据库连接
│   │   ├── handler/        # HTTP请求处理器
│   │   ├── middleware/     # Gin中间件（认证、CORS、日志）
│   │   ├── model/          # GORM数据模型
│   │   ├── router/         # 路由定义
│   │   └── service/        # 业务逻辑层
│   └── pkg/                # 公共工具包
│       ├── jwt/            # JWT工具
│       ├── logger/         # 日志工具
│       └── utils/          # 通用工具
├── frontend/               # Vue.js前端应用
│   ├── src/
│   │   ├── api/           # API客户端函数
│   │   ├── components/    # 可复用Vue组件
│   │   ├── layouts/       # 布局组件
│   │   ├── router/        # Vue Router配置
│   │   ├── stores/        # Pinia状态管理
│   │   ├── types/         # TypeScript类型定义
│   │   └── views/         # 页面组件
│   └── public/            # 静态资源
├── docs/                   # 项目文档（中文）
├── docker-compose.yml      # Docker Compose配置
└── README.md              # 项目说明
```

## 🚀 快速开始

### 使用 Docker Compose（推荐，最简单）

```bash
# 启动所有服务（PostgreSQL, Redis, 后端, 前端）
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

**访问地址**：
- 前端：http://localhost
- 后端API：http://localhost:8080
- PostgreSQL：localhost:5432
- Redis：localhost:6379

### 本地开发环境

#### 1. 启动依赖服务

```bash
# 启动数据库和缓存（使用Docker）
docker-compose up -d postgres redis

# 或者手动安装：
# PostgreSQL: 安装并创建数据库
# Redis: 安装并启动服务
```

#### 2. 后端开发

```bash
cd backend

# 复制环境变量配置
cp .env.example .env
# 编辑.env文件，根据需要修改配置

# 安装Go依赖
go mod tidy

# 初始化数据库（首次运行）
./run.sh init-db
# 或手动构建并初始化：
# go build -o shortlink-backend ./cmd/server
# ./shortlink-backend --init

# 启动开发服务器
./run.sh start
# 或直接运行：
# go run cmd/server/main.go --server

# 查看服务器日志
tail -f backend.log
```

**默认管理员账户**：
- 用户名：`admin`
- 密码：`admin123`
- 邮箱：`admin@example.com`

#### 3. 前端开发

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build

# 预览生产构建
npm run preview
```

**开发服务器地址**：http://localhost:5173

## ⚙️ 环境变量配置

### 后端环境变量（backend/.env）

| 变量名 | 说明 | 默认值 | 必需 |
|--------|------|--------|------|
| `SERVER_PORT` | 服务端口 | `8080` | 否 |
| `DB_HOST` | 数据库主机 | `localhost` | 是 |
| `DB_PORT` | 数据库端口 | `5432` | 是 |
| `DB_USER` | 数据库用户 | `postgres` | 是 |
| `DB_PASSWORD` | 数据库密码 | `postgres` | 是 |
| `DB_NAME` | 数据库名称 | `shortlink` | 是 |
| `REDIS_ENABLED` | 启用Redis缓存 | `false` | 否 |
| `REDIS_HOST` | Redis主机 | `localhost` | 否 |
| `REDIS_PORT` | Redis端口 | `6379` | 否 |
| `JWT_SECRET` | JWT签名密钥 | - | 是 |
| `JWT_EXPIRE_TIME` | JWT过期时间(小时) | `24` | 否 |
| `APP_DEFAULT_DOMAIN` | 默认短链域名 | `localhost:8080` | 否 |
| `LOG_LEVEL` | 日志级别 | `info` | 否 |

### 前端环境变量

前端配置位于 `frontend/public/config.json`，主要配置后端API地址。

## 📚 API 文档

### 认证接口
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| POST | `/api/auth/login` | 用户登录 | 公开 |
| POST | `/api/auth/register` | 用户注册 | 公开 |

### 用户接口
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/users/me` | 获取当前用户信息 | 认证用户 |
| PUT | `/api/users/me` | 更新当前用户信息 | 认证用户 |
| PUT | `/api/users/me/password` | 修改密码 | 认证用户 |

### 短链接口
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/links` | 获取短链列表（分页） | 认证用户 |
| POST | `/api/links` | 创建短链 | 认证用户 |
| GET | `/api/links/:id` | 获取短链详情 | 认证用户 |
| PUT | `/api/links/:id` | 更新短链 | 认证用户 |
| DELETE | `/api/links/:id` | 删除短链 | 认证用户 |
| GET | `/:code` | 短链重定向 | 公开 |

### 统计接口
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/stats/overview` | 获取统计概览 | 认证用户 |
| GET | `/api/stats/links` | 获取所有短链统计 | 认证用户 |
| GET | `/api/links/:id/stats` | 获取单个短链统计 | 认证用户 |

### 管理接口（需要管理员权限）
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/admin/users` | 获取所有用户 |
| GET | `/api/admin/users/:id` | 获取用户详情 |
| PUT | `/api/admin/users/:id` | 更新用户 |
| DELETE | `/api/admin/users/:id` | 删除用户 |
| GET | `/api/admin/groups` | 获取所有用户组 |
| POST | `/api/admin/groups` | 创建用户组 |
| PUT | `/api/admin/groups/:id` | 更新用户组 |
| DELETE | `/api/admin/groups/:id` | 删除用户组 |
| GET | `/api/admin/domains` | 获取所有域名 |
| POST | `/api/admin/domains` | 创建域名 |
| PUT | `/api/admin/domains/:id` | 更新域名 |
| DELETE | `/api/admin/domains/:id` | 删除域名 |

### 组管理员接口
| 方法 | 路径 | 说明 | 权限 |
|------|------|------|------|
| GET | `/api/group-admin/users` | 获取本组用户 | 组管理员 |
| GET | `/api/group-admin/users/:id` | 获取本组用户详情 | 组管理员 |
| PUT | `/api/group-admin/users/:id` | 更新本组用户 | 组管理员 |
| DELETE | `/api/group-admin/users/:id` | 删除本组用户 | 组管理员 |
| GET | `/api/group-admin/links` | 获取本组短链 | 组管理员 |
| GET | `/api/group-admin/links/:id` | 获取本组短链详情 | 组管理员 |
| PUT | `/api/group-admin/links/:id` | 更新本组短链 | 组管理员 |
| DELETE | `/api/group-admin/links/:id` | 删除本组短链 | 组管理员 |

## 📖 详细文档

项目包含完整的中文开发文档：

- [需求设计文档](docs/01_需求设计.md) - 项目需求分析和功能设计
- [后端开发文档](docs/02_后端开发.md) - Go后端开发指南
- [前端开发文档](docs/03_前端开发.md) - Vue前端开发指南
- [部署运维文档](docs/04_部署运维.md) - 部署和运维指南

## 🔧 开发指南

### 后端开发
1. **添加新功能**：
   - 在 `internal/model/` 中添加数据模型
   - 在 `internal/service/` 中实现业务逻辑
   - 在 `internal/handler/` 中处理HTTP请求
   - 在 `internal/router/router.go` 中添加路由

2. **数据库迁移**：
   - 使用 `migrations/schema.sql` 管理数据库结构
   - 首次运行使用 `--init` 参数初始化数据库

3. **测试**：
   - 运行 `go test ./...` 执行所有测试
   - 查看 `backend/test_group_admin.sh` 组管理员功能测试脚本

### 前端开发
1. **添加新页面**：
   - 在 `src/views/` 中创建Vue组件
   - 在 `src/router/index.ts` 中添加路由
   - 在 `src/api/` 中添加API函数
   - 在 `src/types/index.ts` 中添加类型定义

2. **状态管理**：
   - 使用Pinia管理全局状态
   - 用户状态存储在 `src/stores/user.ts`

3. **样式规范**：
   - 使用Element Plus组件库
   - 组件样式使用 `<style scoped>`
   - 全局样式定义在 `src/style.css`

## 🐳 生产部署

### Docker部署
```bash
# 构建所有镜像
docker-compose build

# 启动生产环境
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 环境配置建议
1. **安全配置**：
   - 修改默认的 `JWT_SECRET`
   - 修改管理员默认密码
   - 启用HTTPS

2. **性能优化**：
   - 启用Redis缓存（设置 `REDIS_ENABLED=true`）
   - 配置数据库连接池
   - 启用GZIP压缩

3. **监控告警**：
   - 配置日志收集
   - 设置健康检查端点
   - 监控数据库连接

## 🤝 贡献指南

1. Fork项目
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 支持与反馈

- 提交Issue报告问题
- 查看文档获取详细指南
- 参考代码示例学习实现

```
# 短链管理系统 (ShortLink Management System)

这是一个基于 **Gin + Vue3** 的前后端分离短链管理系统，适用于学习全栈开发、权限控制和系统部署。

## 📋 项目特性

- **用户管理**: 支持多用户注册、登录、用户分组
- **权限控制**: 三级权限体系（系统管理员、组管理员、普通用户）
- **短链管理**: 创建、编辑、删除短链，支持自定义短码
- **访问统计**: 记录访问日志，提供详细的访问量统计
- **域名管理**: 支持配置多个短链域名
- **高性能**: 支持Redis缓存，降级使用PostgreSQL UNLOGGED表缓存

## 🏗️ 技术架构

### 后端 (Golang)
- **框架**: Gin Web Framework
- **数据库**: PostgreSQL (GORM ORM)
- **缓存**: Redis (可选) / PostgreSQL UNLOGGED表
- **认证**: JWT (JSON Web Token)
- **日志**: Go标准库 slog
- **API文档**: Swagger (待完善)

### 前端 (Vue3)
- **框架**: Vue3 + TypeScript + Composition API
- **状态管理**: Pinia
- **UI组件库**: Element Plus
- **构建工具**: Vite
- **HTTP客户端**: Axios

## 🚀 快速开始

### 环境要求
- Go 1.21+
- Node.js 16+
- PostgreSQL 14+
- Docker (推荐，用于一键部署)

### 后端启动
```bash
cd backend
# 安装依赖
go mod tidy
# 初始化数据库
./init-db.sh
# 启动服务
./run.sh
```

### 前端启动
```bash
cd frontend
# 安装依赖
npm install
# 开发模式
npm run dev
# 生产构建
npm run build
```

### Docker Compose 部署
```bash
# 启动所有服务
docker-compose up -d
```

## 🔐 默认账户

- **用户名**: admin
- **密码**: admin123

> ⚠️ **重要**: 上线前请务必修改默认密码！

## 📁 项目结构

```
gin-vue-demo/
├── backend/          # 后端服务
│   ├── cmd/server/   # 应用入口
│   ├── internal/     # 核心业务逻辑
│   │   ├── config/   # 配置管理
│   │   ├── database/ # 数据库连接
│   │   ├── handler/  # HTTP处理器
│   │   ├── middleware/ # 中间件
│   │   ├── model/    # 数据模型
│   │   ├── router/   # 路由配置
│   │   └── service/  # 业务逻辑
│   └── migrations/   # 数据库迁移
├── frontend/         # 前端应用
│   ├── src/
│   │   ├── api/      # API调用
│   │   ├── components/ # 组件
│   │   ├── layouts/  # 布局
│   │   ├── router/   # 路由
│   │   ├── stores/   # 状态管理
│   │   ├── types/    # TypeScript类型
│   │   └── views/    # 页面组件
└── docker-compose.yml # Docker部署配置
```

## 📝 开发规范

### 后端
- 遵循MVC架构：handler → service → model
- 使用统一的API响应格式
- 所有敏感接口需JWT认证
- 密码使用bcrypt加密存储

### 前端
- 使用TypeScript和Composition API
- 遵循Vue官方风格指南
- API调用统一管理在`src/api/`目录
- 状态管理使用Pinia

## 🐛 已知问题

- Swagger文档集成待完善
- 缺少完整的单元测试和E2E测试
- 高并发场景下访问日志表可能成为性能瓶颈

## 🤝 贡献指南

欢迎提交Issue和Pull Request！请确保：
1. 遵循项目的代码规范
2. 添加必要的测试用例
3. 更新相关文档

## 📄 许可证

MIT License

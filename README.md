# Gin-Vue-Demo

Gin + Vue3 实战项目案例，实现一个短链管理系统。

## 技术选型

采用前后端分离架构，前端采用 Vue3 + ElementPlus ，后端采用 Gin + Gorm。

### 后端

- Gin: Web框架
- Gorm: ORM框架
- PostgreSQL: 关系型数据库
- Redis: 缓存数据库(可选，如果用户未配置，则使用Postgres的UNLOG表作为缓存)
- JWT: 身份认证
- slog: 日志模块

### 前端

- Vue3: 前端框架。使用typescript和组合式API
- ElementPlus: 前端组件库
- Axios: 前端HTTP请求库
- Pinia: 前端状态管理库

## 功能特性

- 用户管理：支持多用户、多用户组
- 权限控制：管理员和普通用户不同权限
- 短链管理：创建、编辑、删除短链
- 访问统计：访问量统计、访问日志
- 域名管理：支持多域名配置

## 项目结构

```
├── backend/                # 后端代码
│   ├── cmd/               # 程序入口
│   ├── internal/          # 内部代码
│   │   ├── config/        # 配置管理
│   │   ├── database/      # 数据库
│   │   ├── handler/       # HTTP处理器
│   │   ├── middleware/    # 中间件
│   │   ├── model/         # 数据模型
│   │   ├── router/        # 路由
│   │   └── service/       # 业务逻辑
│   └── pkg/               # 公共包
├── frontend/              # 前端代码
│   └── src/
│       ├── api/           # API封装
│       ├── components/    # 组件
│       ├── layouts/       # 布局
│       ├── router/        # 路由
│       ├── stores/        # 状态管理
│       ├── types/         # 类型定义
│       └── views/         # 页面
├── docs/                  # 教程文档
├── docker-compose.yml     # Docker编排
└── README.md
```

## 快速开始

### 使用Docker Compose（推荐）

```bash
# 启动所有服务
docker-compose up -d

# 访问前端
open http://localhost

# 访问后端API
curl http://localhost:8080/health
```

### 本地开发

#### 后端

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

#### 前端

```bash
cd frontend
npm install
npm run dev
```

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| SERVER_PORT | 服务端口 | 8080 |
| DB_HOST | 数据库地址 | localhost |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户 | postgres |
| DB_PASSWORD | 数据库密码 | postgres |
| DB_NAME | 数据库名 | shortlink |
| REDIS_ENABLED | 是否启用Redis | false |
| JWT_SECRET | JWT密钥 | - |
| LOG_LEVEL | 日志级别 | info |

## 教程文档

- [01_需求设计](docs/01_需求设计.md)
- [02_后端开发](docs/02_后端开发.md)
- [03_前端开发](docs/03_前端开发.md)
- [04_部署运维](docs/04_部署运维.md)

## API文档

### 认证接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/auth/login | 用户登录 |
| POST | /api/auth/register | 用户注册 |

### 短链接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/links | 短链列表 |
| POST | /api/links | 创建短链 |
| PUT | /api/links/:id | 更新短链 |
| DELETE | /api/links/:id | 删除短链 |
| GET | /:code | 短链跳转 |

### 管理接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/admin/users | 用户列表 |
| GET | /api/admin/groups | 用户组列表 |
| GET | /api/admin/domains | 域名列表 |

## License

MIT

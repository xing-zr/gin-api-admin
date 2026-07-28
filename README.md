# Gin API Admin

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.25.7-00ADD8?logo=go)](go.mod)

基于 **Go + Gin + GORM** 的后台管理 API 服务，配套前端 [admin-web](https://github.com/xing-zr/admin-web) 使用。提供 JWT 鉴权、RBAC 权限、动态菜单、用户/角色/部门管理及完整日志能力，可作为中后台项目的后端起点。

## 项目特性

- **RESTful API**：统一响应格式，接口前缀 `/api`
- **JWT 鉴权**：Access Token + Refresh Token，支持注销与刷新
- **会话安全**：改密/禁用/删除用户时撤销 refresh token 并使旧 access token 失效
- **RBAC 权限**：权限码 → API 路由映射，中间件自动校验
- **动态菜单**：菜单与权限、角色关联，前端按菜单动态注册路由
- **系统管理**：用户、角色、菜单、部门、权限、API 注册
- **日志能力**：登录日志、操作日志（异步写入 + 敏感字段脱敏）、运行日志在线查看
- **验证码登录**：图形验证码，Redis 存储
- **限流与健康检查**：登录/验证码 IP 限流，`/healthz`、`/readyz` 探针
- **多数据库**：MySQL / PostgreSQL（配置切换）
- **可观测性**：Zap 结构化日志 + 日志轮转；HTTP Server 超时配置

## 相关仓库

| 仓库 | 说明 |
|------|------|
| [gin-api-admin](https://github.com/xing-zr/gin-api-admin)（本仓库） | Go 后端 API |
| [admin-web](https://github.com/xing-zr/admin-web) | Vue 3 管理端前端 |

## 技术栈

| 类别 | 技术 |
|------|------|
| 语言 / 框架 | Go 1.25、Gin |
| ORM | GORM |
| 配置 | Viper（YAML） |
| 缓存 | Redis（go-redis/v9） |
| 鉴权 | JWT（golang-jwt/jwt/v5） |
| 日志 | Zap + lumberjack |
| 验证码 | base64Captcha |

## 功能模块

```
健康检查
├── GET  /healthz               存活探针
└── GET  /readyz                就绪探针（DB + Redis）

认证
├── GET  /api/auth/captcha      验证码（IP 限流）
├── POST /api/auth/login        登录（IP 限流）
├── POST /api/auth/refresh      刷新 Access Token
├── POST /api/auth/logout       注销（需 JWT）
└── GET  /api/auth/profile      当前用户信息与菜单

系统管理（/api/admin，需 JWT + ActiveUser + RBAC）
├── 用户管理      /users
├── 角色管理      /roles
├── 菜单管理      /menus
├── 部门管理      /depts
├── 权限管理      /permissions
├── API 注册      /apis
├── 登录日志      /login-logs
├── 操作日志      /op-logs
└── 运行日志      /runtime-logs
```

## 架构概览

```text
┌─────────────┐     /api      ┌──────────────────────────────────┐
│  admin-web  │ ────────────► │  Gin HTTP Server (:9801)         │
│  (Vue 3)    │               │  ├─ JWT / ActiveUser / RBAC      │
└─────────────┘               │  ├─ 限流 / 操作日志（异步）       │
                              │  ├─ Controller → Service         │
                              │  └─ GORM                         │
                              └──────────┬───────────┬───────────┘
                                         │           │
                                    MySQL/PG      Redis
                                    （用户状态缓存、验证码、
                                     Token 黑名单/Refresh、权限缓存）
```

权限校验流程：请求进入 → JWT 解析（含黑名单 / 会话撤销检查）→ 校验账号启用状态（Redis 缓存）→ 匹配已注册 API 路由 → 校验用户是否拥有对应权限码。

## 环境要求

- Go **1.25.7+**
- MySQL 5.7+ 或 PostgreSQL 12+
- Redis 6+

## 快速开始

### 1. 克隆仓库

```bash
git clone https://github.com/xing-zr/gin-api-admin.git
cd gin-api-admin
```

### 2. 配置

复制示例配置并按环境修改：

```bash
cp config_example.yaml config.yaml
```

Windows（PowerShell）：

```powershell
Copy-Item config_example.yaml config.yaml
```

重点配置项：

| 配置项 | 说明 |
|--------|------|
| `path.root_path` | 项目根目录绝对路径（日志等文件落盘） |
| `dbdriver` | `MySQL` 或 `PostgreSQL` |
| `db.*` | 数据库连接信息 |
| `redis.*` | Redis 连接信息 |
| `jwt.secret` | JWT 密钥（**生产环境务必修改，且 ≥32 位**） |
| `jwt.expire_hours` | Access Token 有效期（小时），默认 `72` |
| `jwt.refresh_expire_hours` | Refresh Token 有效期（小时），默认 `168` |
| `trusted_proxies` | 反向代理 IP 白名单；留空则不信任 `X-Forwarded-For` |
| `http_port` | 服务端口，默认 `9801` |

### 3. 创建数据库

在 MySQL / PostgreSQL 中创建空库，例如：

```sql
CREATE DATABASE base_gin CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 迁移与种子数据

```bash
# 创建表结构
go run main.go -migrate

# 填充初始数据（管理员、角色、菜单、权限、API 映射）
go run main.go -seeder
```

执行 seeder 时输入：

```text
AdminSeed
```

也可输入 `all`（效果相同）。该命令可重复执行，用于同步权限定义、API 映射及菜单关联。

### 5. 启动服务

```bash
go run main.go
```

默认地址：`http://127.0.0.1:9801`

### 6. 启动前端

前端为独立仓库，需单独克隆：

```bash
git clone https://github.com/xing-zr/admin-web.git
cd admin-web
npm install
npm run dev
```

前端默认：`http://127.0.0.1:5173`，开发环境已将 `/api` 代理至后端 `9801` 端口。

## 默认账号

种子数据执行后会创建超级管理员：

| 字段 | 值 |
|------|-----|
| 用户名 | `admin` |
| 密码 | `admin123` |

首次登录后请立即修改默认密码。

## 常用命令

| 命令 | 说明 |
|------|------|
| `go run main.go` | 启动 HTTP 服务 |
| `go run main.go -migrate` | 执行数据库迁移 |
| `go run main.go -seeder` | 执行种子数据 |
| `go build -o gin-api-admin .` | 编译二进制 |

## 目录结构

```text
gin-api-admin/
├── app/
│   ├── controller/     # HTTP 控制器
│   ├── service/        # 业务逻辑（含 RBAC、API 路由匹配）
│   ├── model/          # GORM 模型
│   ├── middleware/     # JWT、RBAC、限流、操作日志、CORS、Recovery
│   ├── router/         # 路由注册
│   ├── response/       # 统一响应封装
│   └── server.go       # HTTP 服务启动
├── config/             # 配置加载
├── database/
│   ├── migration.go    # 表迁移
│   └── seeds/          # 种子数据（权限、菜单、管理员）
├── internal/
│   ├── cache/          # Redis 缓存（用户状态等）
│   ├── db/             # 数据库连接
│   ├── jwtutil/        # JWT 签发/解析、Token 存储
│   ├── redis/          # Redis 连接（go-redis/v9）
│   └── logger/         # Zap 日志
├── utils/              # 通用工具（验证码等）
├── config_example.yaml # 配置示例（提交到仓库）
├── config.yaml         # 本地配置（已在 .gitignore，勿提交）
├── main.go             # 程序入口
└── runtime/            # 运行日志目录
```

## 生产部署建议

1. 将 `app_debug` 设为 `false`，Gin 将切换为 Release 模式；此时若 `jwt.secret` 为空或过弱，服务将**拒绝启动**。
2. 使用强随机字符串（≥32 位）替换 `jwt.secret`。
3. 若前面有 Nginx / 负载均衡，配置 `trusted_proxies`，以便限流与日志记录真实客户端 IP：

```yaml
trusted_proxies:
  - 127.0.0.1
  - 10.0.0.0/8
```

4. 前端执行 `npm run build` 后，由 Nginx 等反向代理托管静态资源，并将 `/api` 转发至本服务。
5. 使用 systemd、supervisor 或容器编排保持进程常驻；编译产物示例：

```bash
go build -o gin-api-admin .
./gin-api-admin
```

## 开发说明

### 新增接口与权限

1. 在 `app/router/api.go` 注册路由。
2. 在 `database/seeds/permission_defs.go` 补充权限码与 API 映射。
3. 重新执行 `go run main.go -seeder` 同步到数据库，或在管理端「API 注册」中维护后调用 reload 接口。

### 响应格式

接口统一返回 JSON：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

`code === 0` 表示成功；HTTP 状态码与业务码配合使用，前端 axios 拦截器按 `code` 与 `message` 处理。

### Token 机制简述

| 类型 | 说明 |
|------|------|
| Access Token | JWT，请求头 `Authorization: Bearer <token>` |
| Refresh Token | 随机字符串，存 Redis；用于 `/api/auth/refresh` 换取新 token 对 |
| 注销 | `/api/auth/logout` 将 JTI 加入黑名单并删除 refresh token |
| 强制下线 | 改密、禁用或删除用户时，撤销 refresh token 并使已签发 access token 失效 |

## 参与贡献

欢迎提交 Issue 与 Pull Request。提交前请确保：

- 本地可正常 `-migrate`、`-seeder` 并启动服务
- 不提交 `config.yaml` 及含敏感信息的文件

## 许可证

本项目采用 [MIT License](LICENSE) 开源。

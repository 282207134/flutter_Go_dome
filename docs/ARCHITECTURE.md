# 架构设计文档

本文档描述了 Flutter & Go 混合项目的整体架构设计、技术选型和设计模式。

## 项目概览

这是一个全栈 Web 应用示例，包含：
- **后端**: Go + Gin 框架，提供 RESTful API
- **前端**: Flutter，支持 Android、iOS、Web 和 Desktop
- **数据库**: SQLite（开发环境），可扩展到 PostgreSQL

## 系统架构

```
┌─────────────────────────────────────────────────────────────┐
│                     Flutter Frontend                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                 UI Screens                            │   │
│  │  (登录/注册/首页/档案/帖子列表/帖子详情)                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              State Management (Provider)              │   │
│  │  (AuthProvider, PostProvider)                         │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │           HTTP Client (Dio)                           │   │
│  │  - 请求拦截器                                         │   │
│  │  - 响应拦截器                                         │   │
│  │  - 错误处理                                           │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
                         ↕ HTTPS
┌─────────────────────────────────────────────────────────────┐
│                   Go Backend (Gin)                           │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                    Router                            │   │
│  │  - /api/v1/auth/*      (认证端点)                    │   │
│  │  - /api/v1/users/*     (用户端点)                    │   │
│  │  - /api/v1/posts/*     (帖子端点)                    │   │
│  │  - /api/v1/comments/*  (评论端点)                    │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                  Middleware                           │   │
│  │  - CORS 中间件                                       │   │
│  │  - 日志中间件                                        │   │
│  │  - 认证中间件 (JWT)                                 │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                 Handlers (业务逻辑)                   │   │
│  │  - AuthHandler       (认证处理)                      │   │
│  │  - UserHandler       (用户处理)                      │   │
│  │  - PostHandler       (帖子处理)                      │   │
│  │  - CommentHandler    (评论处理)                      │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │                    Models                            │   │
│  │  - User                                              │   │
│  │  - Post                                              │   │
│  │  - Comment                                           │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │               Database (GORM)                         │   │
│  │  - 数据库连接管理                                    │   │
│  │  - 数据库迁移                                        │   │
│  │  - 查询构建                                          │   │
│  └──────────────────────────────────────────────────────┘   │
│                         ↓                                    │
│  ┌──────────────────────────────────────────────────────┐   │
│  │            SQLite Database                           │   │
│  │  - users 表                                          │   │
│  │  - posts 表                                          │   │
│  │  - comments 表                                       │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

## 后端架构

### 项目结构

```
backend/
├── main.go                  # 应用入口
├── go.mod                   # Go 模块定义
├── internal/
│   ├── config/             # 配置管理
│   │   └── config.go       # 环境变量配置加载
│   ├── db/                 # 数据库相关
│   │   └── database.go     # 数据库初始化和迁移
│   ├── models/             # 数据模型
│   │   └── models.go       # User, Post, Comment 模型定义
│   ├── handlers/           # HTTP 请求处理器
│   │   ├── auth.go         # 认证处理
│   │   ├── user.go         # 用户处理
│   │   ├── post.go         # 帖子处理
│   │   ├── comment.go      # 评论处理
│   │   └── health.go       # 健康检查处理
│   ├── middleware/         # 中间件
│   │   └── middleware.go   # CORS、日志、认证中间件
│   └── server/             # 服务器配置
│       └── server.go       # HTTP 服务器设置和路由
└── app.db                  # SQLite 数据库文件
```

### 分层架构

后端采用 **分层架构** 模式：

#### 1. **Router/Server 层**
- 定义路由和端点
- 配置中间件
- 处理 HTTP 请求/响应

#### 2. **Handler 层**
- 处理 HTTP 请求
- 请求参数验证
- 调用业务逻辑
- 返回响应

#### 3. **Model/Data 层**
- 定义数据结构
- 数据库操作
- 数据验证

#### 4. **Database 层**
- 数据库连接
- 查询执行
- 事务管理

### 设计模式

#### 1. **依赖注入**
```go
// Handler 通过构造函数注入依赖
type UserHandler struct {
    db     *gorm.DB
    logger *zap.Logger
}

func NewUserHandler(db *gorm.DB, logger *zap.Logger) *UserHandler {
    return &UserHandler{db: db, logger: logger}
}
```

#### 2. **中间件链**
```go
// 在服务器初始化时添加中间件
s.engine.Use(
    middleware.CORSMiddleware(s.config),
    middleware.LoggingMiddleware(s.logger),
)
```

#### 3. **错误处理**
- 使用 HTTP 状态码表示不同的错误情况
- 返回结构化的错误信息
- 记录详细的错误日志

#### 4. **数据验证**
- 在 Handler 层进行请求参数验证
- 使用 struct tags 定义验证规则
- 返回详细的验证错误信息

### 认证流程

```
用户 → 登录请求 → 验证密码 → 生成 JWT Token → 返回 Token
         ↓
      后续请求 + Token → AuthMiddleware 验证 → 获取用户 ID → 处理请求
```

**JWT 令牌**:
- 算法: HS256
- 过期时间: 24 小时
- 包含信息: 用户 ID (sub claim)

## 前端架构

### 项目结构

```
frontend/
├── lib/
│   ├── main.dart                          # 应用入口
│   └── src/
│       ├── config/
│       │   └── api_config.dart           # API 配置和端点
│       ├── models/
│       │   ├── user_model.dart           # 用户数据模型
│       │   └── post_model.dart           # 帖子数据模型
│       ├── providers/
│       │   ├── auth_provider.dart        # 认证状态管理
│       │   └── post_provider.dart        # 帖子状态管理
│       ├── routes/
│       │   └── app_routes.dart           # 路由配置
│       ├── screens/
│       │   ├── login_screen.dart         # 登录屏幕
│       │   ├── register_screen.dart      # 注册屏幕
│       │   ├── home_screen.dart          # 首页屏幕
│       │   └── profile_screen.dart       # 用户档案屏幕
│       └── theme/
│           └── app_theme.dart            # 主题配置
├── test/                                  # 测试文件
└── pubspec.yaml                           # 依赖配置
```

### 状态管理架构

使用 **Provider** 实现状态管理：

#### AuthProvider
- 管理认证状态
- 处理登录/注册/登出
- 存储 JWT 令牌和用户信息

#### PostProvider
- 管理帖子数据
- 处理帖子列表/详情/创建/更新/删除
- 管理分页状态

### 分层设计

```
Screens (UI)
    ↓
Providers (State Management)
    ↓
Models (Data Model)
    ↓
API Config (API 端点配置)
    ↓
HTTP Client (Dio)
```

### 路由导航

使用 **GoRouter** 实现路由管理：

```
/                    → 首页 (需认证)
/login               → 登录页面 (未认证)
/register            → 注册页面 (未认证)
/profile             → 用户档案 (需认证)
/post/:id            → 帖子详情 (需认证)
```

### 认证流程

```
登录/注册 → 获取 Token 和用户信息 → 存储到 SharedPreferences
    ↓
设置 Dio 请求头: Authorization: Bearer <token>
    ↓
后续请求时自动附加认证信息
    ↓
Token 过期 → 自动登出并跳转到登录页面
```

## 数据库设计

### 表结构

#### Users 表
```sql
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    username TEXT UNIQUE NOT NULL,
    email TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    nickname TEXT,
    avatar TEXT,
    bio TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);
```

#### Posts 表
```sql
CREATE TABLE posts (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    status TEXT DEFAULT 'draft',
    like_count INTEGER DEFAULT 0,
    view_count INTEGER DEFAULT 0,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

#### Comments 表
```sql
CREATE TABLE comments (
    id TEXT PRIMARY KEY,
    post_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    content TEXT NOT NULL,
    like_count INTEGER DEFAULT 0,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### 关系图

```
┌─────────────┐
│    User     │
│  ┌────────┐ │
│  │ id(PK) │ │
│  │username │
│  │ email   │
│  │ ...     │
│  └────────┘ │
└─────────────┘
      │ 1
      │
      │ n
      ├──────────────┬──────────────┐
      │              │              │
      v n            v n            v
┌─────────────┐ ┌─────────────┐
│    Post     │ │  Comment    │
│ ┌────────┐ │ │ ┌────────┐ │
│ │ id(PK) │ │ │ │ id(PK) │ │
│ │user_id │──┼─┼─user_id │ │
│ │ title  │ │ │ │post_id ──┐
│ │content │ │ │ │content  │
│ │ ...    │ │ │ │ ...     │ │
│ └────────┘ │ │ └────────┘ │ │
└─────────────┘ └─────────────┘
      │ 1            │ n
      │              │
      └──────────────┘
```

## API 版本管理

- 当前 API 版本: v1
- 所有端点都以 `/api/v1` 作为前缀
- 未来如果有重大变更，可以创建 `/api/v2` 而不破坏已有的 API

## 安全考虑

### 1. 密码管理
- 使用 bcrypt 加密密码
- 密码成本因子: bcrypt.DefaultCost (10)

### 2. 认证授权
- 使用 JWT 令牌进行身份验证
- 令牌包含用户 ID，用于识别请求者
- CORS 中间件配置

### 3. 数据验证
- 所有输入都进行验证
- 使用 struct tags 定义验证规则
- 返回验证错误信息

### 4. 错误处理
- 不在错误信息中暴露敏感信息
- 记录详细的错误日志用于调试
- 使用通用错误消息给客户端

## 性能考虑

### 后端
- 使用连接池管理数据库连接
- 实现请求分页，避免一次性加载过多数据
- 使用适当的数据库索引

### 前端
- 使用 Provider 缓存数据
- 实现列表虚拟化
- 使用 SharedPreferences 本地存储

## 可扩展性

### 后端
- 支持从 SQLite 迁移到 PostgreSQL
- 可以添加缓存层（Redis）
- 支持微服务架构

### 前端
- 模块化设计，便于功能扩展
- 易于添加新的提供程序和屏幕

## 开发工作流

```
开发分支 → 功能开发 → 代码审查 → 合并到 main → 部署
```

## 部署架构

```
本地开发环境
    ↓
Git 推送到代码仓库
    ↓
CI/CD 流水线触发
    ↓
运行测试和代码检查
    ↓
构建后端二进制文件
    ↓
构建前端应用包
    ↓
部署到生产环境
```

## 扩展建议

1. **添加缓存层**: 使用 Redis 缓存热点数据
2. **消息队列**: 使用 RabbitMQ 或 Kafka 处理异步任务
3. **日志系统**: 集成 ELK Stack 进行日志管理
4. **监控告警**: 使用 Prometheus + Grafana 进行性能监控
5. **API 文档**: 使用 Swagger/OpenAPI 自动生成 API 文档
6. **单元测试**: 为 Go 和 Flutter 代码编写更多单元测试
7. **集成测试**: 实现端到端的集成测试


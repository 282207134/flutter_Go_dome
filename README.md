# Flutter 和 Go 混合项目 - 学习指南

一个展示 Flutter 前端和 Go 后端最佳实践的完整项目示例。

## 项目结构

```
.
├── backend/                    # Go 后端项目
│   ├── cmd/                   # 命令行应用入口
│   ├── internal/              # 内部包（私有）
│   ├── api/                   # API 相关
│   ├── config/                # 配置管理
│   ├── go.mod                 # Go 模块定义
│   └── main.go                # 主程序入口
├── frontend/                  # Flutter 前端项目
│   ├── lib/                   # Dart 源代码
│   ├── test/                  # 测试代码
│   └── pubspec.yaml           # Flutter 依赖配置
├── docs/                      # 文档目录
│   ├── API_REFERENCE.md       # API 接口文档
│   ├── ARCHITECTURE.md        # 架构设计文档
│   └── BEST_PRACTICES.md      # 最佳实践指南
├── docker-compose.yml         # Docker 编排文件
└── README.md                  # 项目说明
```

## 快速开始

### 后端启动

```bash
cd backend
go mod tidy
go run main.go
```

后端将在 `http://localhost:8080` 启动

### 前端启动

```bash
cd frontend
flutter pub get
flutter run
```

## 主要功能

- **用户管理**: 用户注册、登录、信息查询
- **数据操作**: 数据的增删改查
- **实时通知**: WebSocket 实时数据推送
- **文件上传**: 支持文件上传和管理

## 技术栈

### 后端（Go）
- **框架**: Gin Web Framework
- **数据库**: SQLite/PostgreSQL
- **ORM**: GORM
- **认证**: JWT
- **日志**: Zap

### 前端（Flutter）
- **框架**: Flutter 3.x
- **状态管理**: Provider/Riverpod
- **网络请求**: Dio
- **存储**: GetStorage
- **JSON序列化**: Freezed

## 文档导航

- [API 接口文档](docs/API_REFERENCE.md) - 详细的 API 端点说明
- [架构设计](docs/ARCHITECTURE.md) - 系统架构和设计模式
- [最佳实践](docs/BEST_PRACTICES.md) - 开发规范和最佳实践

## 开发规范

### 代码风格
- Go: 遵循官方 Go 代码风格指南
- Flutter/Dart: 遵循官方 Dart 代码风格指南
- 所有代码提交需要通过代码审查

### 注释规范
- 所有公开 API 必须有中文注释说明
- 复杂逻辑需要详细的中文注释
- 函数需要说明参数和返回值

### 提交规范
- 遵循 Conventional Commits 规范
- 提交消息使用中文
- 每个提交应该是原子的

## 贡献指南

1. 从 main 分支创建功能分支
2. 完成功能开发和测试
3. 提交代码进行审查
4. 合并到 main 分支

## 许可证

MIT License

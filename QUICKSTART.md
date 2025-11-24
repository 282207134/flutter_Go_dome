# 快速开始指南

本指南将帮助您快速启动并运行 Flutter & Go 混合项目。

## 系统要求

### 后端开发环境
- Go 1.21 或更高版本
- Git
- （可选）GCC/Clang（项目已使用纯 Go 的 `github.com/glebarez/sqlite` 驱动，即使没有 CGO 也能运行）

### 前端开发环境
- Flutter 3.x
- Dart SDK（包含在 Flutter 中）
- Android Studio 或 VS Code（推荐）
- 手机模拟器或真机设备
- （可选）Chrome/Edge 浏览器用于 Flutter Web 调试

## 项目初始化

### 1. 克隆仓库

```bash
git clone <repository-url>
cd flutter-go-hybrid
```

### 2. 配置后端

```bash
# 进入后端目录
cd backend

# 复制环境变量文件
cp .env.example .env

# 编辑 .env 文件（可选）
# 配置 PORT、DB_PATH 等参数
nano .env

# 安装 Go 依赖
go mod tidy

# 下载依赖
go mod download
```

### 3. 配置前端

```bash
# 进入前端目录
cd frontend

# 如需 Web 端调试，首次运行前启用 Web 支持
flutter config --enable-web
# 如果是旧版本或刚拉取的仓库，可执行一次以下命令生成 web 目录
flutter create . --platforms web

# 获取 Flutter 依赖
flutter pub get

# 生成代码（如果需要）
flutter pub run build_runner build
```

## 启动应用

### 方式 1：分别启动后端和前端

#### 启动后端

```bash
cd backend

# 运行开发服务器
go run main.go

# 或者构建后运行
go build -o app main.go
./app
```

**预期输出：**
```
初始化日志成功
配置加载成功
数据库初始化成功
启动服务器, 地址=:8080
```

检查健康状态：
```bash
curl http://localhost:8080/health
```

#### 启动前端

在另一个终端窗口：

```bash
cd frontend

# 在模拟器上运行（需要先启动模拟器）
flutter run

# 或者在特定设备上运行
flutter run -d <device_id>

# 在 Chrome 上运行 Flutter Web（首次运行可能看到 --no-sandbox 提示，可忽略）
flutter run -d chrome

# 查看可用设备
flutter devices
```

### 方式 2：使用 Docker Compose（可选）

```bash
# 在项目根目录
docker-compose up

# 后台运行
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 首次使用流程

### 1. 创建账户

应用启动时，会自动跳转到登录页面。

1. 点击 "注册" 按钮
2. 填写以下信息：
   - **用户名**: 3-32 个字符（如 `testuser`）
   - **邮箱**: 有效的邮箱地址（如 `test@example.com`）
   - **密码**: 至少 6 个字符（如 `password123`）
   - **昵称**: 可选

3. 点击 "注册" 按钮
4. 注册成功后自动登录并进入首页

### 2. 浏览首页

首页会显示所有已发布的帖子列表。

- **下拉刷新**: 刷新帖子列表
- **点击帖子**: 查看帖子详情
- **浏览数**: 帖子被查看的次数
- **点赞数**: 帖子被点赞的次数

### 3. 创建帖子

在首页点击右下角的 **"+"** 按钮创建新帖子。

1. 输入帖子标题（1-200 字符）
2. 输入帖子内容（1-10000 字符）
3. 点击 "创建" 按钮

创建的帖子状态为 "已发布"，会立即显示在首页。

### 4. 查看个人档案

点击右上角的 **人形图标** 查看个人档案。

在这个页面可以：
- 查看用户名（只读）
- 查看邮箱（只读）
- 编辑昵称
- 编辑个人简介
- 点击 "保存更改" 保存修改

### 5. 登出

点击右上角的 **登出图标** 登出账户。

登出后会跳转到登录页面。

## 测试 API

### 使用 curl 测试

#### 1. 注册用户

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "nickname": "Test User"
  }'
```

响应示例：
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "testuser",
    "email": "test@example.com",
    "nickname": "Test User",
    "is_active": true
  }
}
```

#### 2. 登录

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

#### 3. 获取当前用户信息

使用从登录响应中获取的 token：

```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_TOKEN"
```

#### 4. 创建帖子

```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "我的第一篇帖子",
    "content": "这是帖子内容",
    "status": "published"
  }'
```

#### 5. 获取帖子列表

```bash
curl -X GET "http://localhost:8080/api/v1/posts?page=1&page_size=10"
```

#### 6. 获取帖子详情

```bash
curl -X GET http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000
```

### 使用 Postman 测试

1. 打开 Postman
2. 导入 API 文档中的示例
3. 配置 environment 变量：
   - `base_url`: `http://localhost:8080/api/v1`
   - `token`: JWT token（从登录响应中获取）

## 常见问题

### Q: 后端启动时报错 "address already in use"

**A**: 端口 8080 已被占用。

解决方案：
1. 修改 `.env` 文件中的 `PORT` 值
2. 或者找到占用该端口的进程并终止它

```bash
# 在 macOS/Linux 上查找进程
lsof -i :8080

# 终止进程
kill -9 <PID>
```

### Q: Flutter 应用无法连接到后端

**A**: 检查以下几点：

1. 后端是否正常运行：
   ```bash
   curl http://localhost:8080/health
   ```

2. 前端 API 配置是否正确：
   - 检查 `lib/src/config/api_config.dart` 中的 `_baseUrl`
   - 如果在真机上测试，使用实际的服务器 IP 地址而不是 `localhost`

3. 网络连接是否正常：
   - 确保手机和电脑在同一网络

### Q: Chrome 顶部提示“不受支持的命令行标记：--no-sandbox”

**A**: 这是 Flutter 在调试模式下启动 Chrome 时自动附带的命令行参数，只影响调试浏览器的安全提示，不影响应用功能。可以放心继续使用，或改用 `flutter run -d edge` 等其它浏览器。

### Q: 数据库错误或数据丢失

**A**: 重新初始化数据库：

```bash
# 删除现有数据库
rm backend/app.db

# 重新启动后端，会自动创建新数据库
cd backend
go run main.go
```

### Q: 忘记 JWT Token

**A**: 重新登录获取新 Token：

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "your_username",
    "password": "your_password"
  }'
```

## 开发工作流

### 提交代码

```bash
# 查看改动
git status

# 添加文件
git add .

# 提交代码
git commit -m "feat: 添加用户认证功能"

# 推送到远程仓库
git push origin feat-branch-name
```

### 代码风格检查

#### Go 代码格式化
```bash
cd backend
go fmt ./...
go vet ./...
```

#### Dart 代码格式化
```bash
cd frontend
dart format lib/
dart analyze lib/
```

## 后续学习

1. **阅读文档**
   - [API 接口文档](docs/API_REFERENCE.md)
   - [架构设计文档](docs/ARCHITECTURE.md)
   - [最佳实践指南](docs/BEST_PRACTICES.md)

2. **修改代码**
   - 添加新的 API 端点
   - 实现新的 UI 功能
   - 添加数据库模型

3. **测试应用**
   - 编写单元测试
   - 进行集成测试
   - 性能测试

4. **部署应用**
   - 构建 Flutter 应用
   - 部署后端服务
   - 配置生产环境

## 获得帮助

- 查看项目中的注释（都是中文）
- 查看 `docs/` 目录下的详细文档
- 查看代码示例和模式

## 下一步

现在您已经可以：
- ✅ 启动后端服务器
- ✅ 运行 Flutter 应用
- ✅ 创建账户和发布帖子
- ✅ 测试 API 接口

继续探索项目的更多功能，阅读代码注释和文档，祝您学习愉快！


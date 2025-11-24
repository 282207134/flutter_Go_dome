# 前后端通信流程指南

本文档聚焦 Flutter 前端与 Go 后端之间的通信细节，帮助你快速理解一次完整请求从 UI 到数据库的生命周期，并在调试或扩展功能时作为参考。

## 1. 系统拓扑概览

| 角色 | 技术栈 | 说明 |
| --- | --- | --- |
| 前端 | Flutter 3.x、Dio、Provider、SharedPreferences | 通过 `AuthProvider`、`PostProvider` 等类组织业务逻辑，使用 `Dio` 发送 HTTP 请求。 |
| 后端 | Go 1.21、Gin、GORM、`github.com/glebarez/sqlite` | 监听 `:8080`，提供 `/api/v1` REST API，使用无 CGO 的 SQLite 驱动。 |
| 传输协议 | HTTPS/HTTP | 开发环境默认为 `http://localhost:8080`，生产可切换为 HTTPS。 |

### 基础地址与配置

- 前端统一从 `ApiConfig` 读取基础 URL，默认为 `http://localhost:8080/api/v1`。
- 超时：连接 & 读取超时均为 30 秒（`ApiConfig.connectionTimeout`、`receiveTimeout`）。
- 健康检查走 `/health`（`ApiConfig.getHealthCheckUrl()`），常用于启动前验证。

## 2. 生命周期与调用顺序

1. **应用启动**：`main.dart` 初始化 `ApiConfig`，创建 `AuthProvider`、`PostProvider` 等。
2. **Dio 初始化**：每个 Provider 设置 `baseUrl`，并在需要时动态注入 `Authorization` 头。
3. **健康检查（可选）**：UI 层可先访问 `/health` 判断后端是否可用。
4. **用户操作**：如注册/登录/刷新帖子等，通过 Provider 触发对应 API。
5. **响应处理**：成功时更新状态、写入本地缓存；失败时显示错误提示并记录日志。

下文以主要业务为例展示细节。

## 3. 认证通信流程

### 3.1 注册 `/auth/register`

1. 用户在 `register_screen.dart` 填写表单，触发 `AuthProvider.register`。
2. Provider 进入 `AuthState.authenticating`，调用：
   ```dart
   _dio.post('/auth/register', data: {...});
   ```
3. 后端 `AuthHandler.Register` 校验参数、写入数据库、签发 JWT。
4. 成功响应：
   ```json
   {
     "token": "<JWT>",
     "user": { "id": "...", "username": "...", ... }
   }
   ```
5. Provider 将 token 存入 `SharedPreferences` (`auth_token`)，并进入 `authenticated` 状态。

### 3.2 登录 `/auth/login`

流程与注册基本一致，差异在于请求体只包含 `username`/`password`。成功后同样缓存 JWT、刷新用户信息。

### 3.3 自动登录与 Token 维护

- 应用启动时 `AuthProvider` 会执行 `_loadStoredToken`，若本地存在 token：
  1. 将 token 写入 `Dio` 的 `Authorization` 头；
  2. 请求 `/users/me` 校验并拉取最新用户资料。
- 登出 (`logout`) 会清空内存状态和本地 token，所有 Provider 随即转为未认证。

## 4. 帖子与评论通信流程

### 4.1 列表与分页 `/posts`

1. `PostProvider.loadPosts` 发送 GET `/posts?page=1&page_size=10`。
2. 后端 `PostHandler.ListPosts` 返回：
   ```json
   {
     "items": [ { "id": "...", "title": "...", ... }, ... ],
     "total_pages": 3,
     "total_items": 25
   }
   ```
3. Provider 映射为 `Post` 模型，更新 `_posts`、`_currentPage` 等。

### 4.2 帖子详情 `/posts/:postId`

`PostProvider.getPost(postId)` 直接 GET，后端返回完整帖子的 JSON，供 `home_screen.dart` 或详情页展示。

### 4.3 受保护的帖子操作

创建、更新、删除需要认证：

| 操作 | 方法 | 路径 | 请求体 |
| --- | --- | --- | --- |
| 创建帖子 | POST | `/posts` | `title`, `content`, `status` |
| 更新帖子 | PUT | `/posts/:postId` | 任意字段 |
| 删除帖子 | DELETE | `/posts/:postId` | 无 |

在调用上述接口前，需确保 `PostProvider.setAuthToken(authProvider.token)` 已被执行，从而自动带上 `Authorization: Bearer <JWT>`。

### 4.4 评论 `/posts/:postId/comments`

- 列表：GET `/posts/:postId/comments`
- 创建：POST `/posts/:postId/comments`
- 删除：DELETE `/posts/:postId/comments/:commentId`

评论组同样由 Gin 中的 `/posts/:postId/comments` 路由承载，其中 POST/DELETE 受 `AuthMiddleware` 保护。

## 5. 错误处理与重试

前端统一通过 `_handleError` 解析 `DioException`：

- 若响应体为 `{ "错误": "<message>" }`，直接展示该信息。
- 其它情况返回 `网络错误` 或 `未知错误`。
- 当 `_getCurrentUser` 因 token 失效失败时，会自动 `logout`，迫使用户重新登录。

后端则对常见错误返回带中文字段的 JSON，例如：

```json
{
  "错误": "缺少认证 token"
}
```

这使前端能够无缝复用相同的错误解析逻辑。

## 6. 安全与跨域

- **CORS**：`CORSMiddleware` 默认允许任意来源、GET/POST/PUT/DELETE/OPTIONS 方法，满足 Web 调试需要。
- **认证**：所有私有路由都挂载在 `AuthMiddleware` 之下，要求 `Authorization: Bearer <JWT>`。
- **存储**：token 仅保存在本地 `SharedPreferences`，如需更高安全等级，可替换为加密存储或后端刷新机制。

## 7. Web 平台注意事项

- `flutter run -d chrome` 会附带 `--no-sandbox` 提示，这是 Flutter 调试模式的默认行为，不影响接口调用。
- 若要在真机或同局域网设备上调试，请将 `ApiConfig._baseUrl` 改为主机的局域网 IP。

---

通过以上流程，你可以快速定位任意一次前后端交互所经过的组件。如需扩展新接口，推荐遵循以下步骤：

1. 在 Go 后端新增 Handler + 路由；
2. 更新 `ApiConfig` 暴露新的端点常量；
3. 在对应 Provider 中封装新的 `Dio` 调用；
4. 更新 UI 并在必要时扩展本指南，保持文档同步。


# API 接口参考文档

完整的 Flutter & Go 混合项目 API 接口文档。所有请求都应该包含适当的 `Content-Type: application/json` 请求头。

## 基础信息

- **基础 URL**: `http://localhost:8080/api/v1`
- **超时时间**: 30 秒
- **认证方式**: JWT Bearer Token（在 Authorization 请求头中）

## 响应格式

所有 API 响应都是 JSON 格式。

### 成功响应

```json
{
  "data": {},
  "message": "操作成功"
}
```

### 错误响应

```json
{
  "错误": "错误信息描述"
}
```

---

## 认证接口

### 1. 用户注册

**端点**: `POST /auth/register`

**描述**: 创建新用户账户

**请求参数**:
```json
{
  "username": "string (必填, 3-32 字符)",
  "email": "string (必填, 有效邮箱格式)",
  "password": "string (必填, 至少 6 字符)",
  "nickname": "string (可选)"
}
```

**成功响应** (状态码: 201):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid-string",
    "username": "username",
    "email": "user@example.com",
    "nickname": "昵称",
    "avatar": "https://...",
    "bio": "简介",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**错误响应** (状态码: 400/409):
- 400: 请求格式错误
- 409: 用户名或邮箱已被注册

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "password123",
    "nickname": "John"
  }'
```

---

### 2. 用户登录

**端点**: `POST /auth/login`

**描述**: 用户登录并获取 JWT 令牌

**请求参数**:
```json
{
  "username": "string (必填, 用户名或邮箱)",
  "password": "string (必填)"
}
```

**成功响应** (状态码: 200):
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid-string",
    "username": "username",
    "email": "user@example.com",
    "nickname": "昵称",
    "avatar": "https://...",
    "bio": "简介",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

**错误响应** (状态码: 401/403):
- 401: 用户名或密码错误
- 403: 账户未激活

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "password123"
  }'
```

---

## 用户接口

### 3. 获取当前用户信息

**端点**: `GET /users/me`

**描述**: 获取登录用户的详细信息

**认证**: 必需 (Bearer Token)

**成功响应** (状态码: 200):
```json
{
  "id": "uuid-string",
  "username": "username",
  "email": "user@example.com",
  "nickname": "昵称",
  "avatar": "https://...",
  "bio": "简介",
  "is_active": true,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 401/404):
- 401: 未授权或 Token 过期
- 404: 用户不存在

**示例**:
```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

### 4. 更新用户档案

**端点**: `PUT /users/me`

**描述**: 更新当前登录用户的档案信息

**认证**: 必需 (Bearer Token)

**请求参数**:
```json
{
  "nickname": "string (可选)",
  "avatar": "string (可选, URL)",
  "bio": "string (可选)"
}
```

**成功响应** (状态码: 200):
```json
{
  "id": "uuid-string",
  "username": "username",
  "email": "user@example.com",
  "nickname": "新昵称",
  "avatar": "https://...",
  "bio": "新简介",
  "is_active": true,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 400/401/500):
- 400: 请求格式错误
- 401: 未授权
- 500: 服务器错误

**示例**:
```bash
curl -X PUT http://localhost:8080/api/v1/users/me \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "nickname": "新昵称",
    "bio": "这是我的新简介"
  }'
```

---

### 5. 获取指定用户信息

**端点**: `GET /users/:id`

**描述**: 获取指定用户的公开信息

**路径参数**:
- `id` (string): 用户 UUID

**认证**: 必需 (Bearer Token)

**成功响应** (状态码: 200):
```json
{
  "id": "uuid-string",
  "username": "username",
  "email": "user@example.com",
  "nickname": "昵称",
  "avatar": "https://...",
  "bio": "简介",
  "is_active": true,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 401/404):
- 401: 未授权
- 404: 用户不存在

**示例**:
```bash
curl -X GET http://localhost:8080/api/v1/users/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 帖子接口

### 6. 获取帖子列表

**端点**: `GET /posts`

**描述**: 获取已发布的帖子列表（分页）

**查询参数**:
- `page` (int, 可选): 页码，默认 1
- `page_size` (int, 可选): 每页数量，默认 10，最大 100

**成功响应** (状态码: 200):
```json
{
  "items": [
    {
      "id": "uuid-string",
      "user_id": "uuid-string",
      "user": {
        "id": "uuid-string",
        "username": "author_name",
        "nickname": "作者昵称",
        "avatar": "https://..."
      },
      "title": "帖子标题",
      "content": "帖子内容",
      "status": "published",
      "like_count": 10,
      "view_count": 100,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 100,
  "page": 1,
  "page_size": 10,
  "total_pages": 10
}
```

**示例**:
```bash
curl -X GET "http://localhost:8080/api/v1/posts?page=1&page_size=10"
```

---

### 7. 获取帖子详情

**端点**: `GET /posts/:id`

**描述**: 获取指定帖子的详细信息（会增加浏览数）

**路径参数**:
- `id` (string): 帖子 UUID

**成功响应** (状态码: 200):
```json
{
  "id": "uuid-string",
  "user_id": "uuid-string",
  "user": {
    "id": "uuid-string",
    "username": "author_name",
    "nickname": "作者昵称",
    "avatar": "https://..."
  },
  "title": "帖子标题",
  "content": "帖子详细内容",
  "status": "published",
  "like_count": 10,
  "view_count": 101,
  "comments": [
    {
      "id": "uuid-string",
      "post_id": "uuid-string",
      "user_id": "uuid-string",
      "user": {
        "id": "uuid-string",
        "username": "commenter",
        "nickname": "评论者"
      },
      "content": "评论内容",
      "like_count": 2,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 404):
- 404: 帖子不存在

**示例**:
```bash
curl -X GET http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000
```

---

### 8. 创建帖子

**端点**: `POST /posts`

**描述**: 创建新帖子

**认证**: 必需 (Bearer Token)

**请求参数**:
```json
{
  "title": "string (必填, 1-200 字符)",
  "content": "string (必填, 1-10000 字符)",
  "status": "string (可选, 'draft' 或 'published', 默认 'draft')"
}
```

**成功响应** (状态码: 201):
```json
{
  "id": "uuid-string",
  "user_id": "uuid-string",
  "title": "新帖子标题",
  "content": "新帖子内容",
  "status": "draft",
  "like_count": 0,
  "view_count": 0,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 400/401/500):
- 400: 请求格式错误
- 401: 未授权
- 500: 服务器错误

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "title": "我的第一篇帖子",
    "content": "这是帖子内容",
    "status": "published"
  }'
```

---

### 9. 更新帖子

**端点**: `PUT /posts/:id`

**描述**: 更新帖子信息（仅帖子作者可更新）

**认证**: 必需 (Bearer Token)

**路径参数**:
- `id` (string): 帖子 UUID

**请求参数**:
```json
{
  "title": "string (可选)",
  "content": "string (可选)",
  "status": "string (可选, 'draft' 或 'published')"
}
```

**成功响应** (状态码: 200):
```json
{
  "id": "uuid-string",
  "user_id": "uuid-string",
  "title": "更新后的标题",
  "content": "更新后的内容",
  "status": "published",
  "like_count": 5,
  "view_count": 50,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:01:00Z"
}
```

**错误响应** (状态码: 400/401/403/404):
- 400: 请求格式错误
- 401: 未授权
- 403: 无权限修改此帖子
- 404: 帖子不存在

**示例**:
```bash
curl -X PUT http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "title": "更新的标题",
    "content": "更新的内容"
  }'
```

---

### 10. 删除帖子

**端点**: `DELETE /posts/:id`

**描述**: 删除帖子（仅帖子作者可删除）

**认证**: 必需 (Bearer Token)

**路径参数**:
- `id` (string): 帖子 UUID

**成功响应** (状态码: 200):
```json
{
  "消息": "帖子删除成功"
}
```

**错误响应** (状态码: 401/403/404):
- 401: 未授权
- 403: 无权限删除此帖子
- 404: 帖子不存在

**示例**:
```bash
curl -X DELETE http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 评论接口

### 11. 获取评论列表

**端点**: `GET /posts/:postId/comments`

**描述**: 获取指定帖子的评论列表（分页）

**路径参数**:
- `postId` (string): 帖子 UUID

**查询参数**:
- `page` (int, 可选): 页码，默认 1
- `page_size` (int, 可选): 每页数量，默认 20，最大 100

**成功响应** (状态码: 200):
```json
{
  "items": [
    {
      "id": "uuid-string",
      "post_id": "uuid-string",
      "user_id": "uuid-string",
      "user": {
        "id": "uuid-string",
        "username": "commenter",
        "nickname": "评论者"
      },
      "content": "评论内容",
      "like_count": 2,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 50,
  "page": 1,
  "page_size": 20,
  "total_pages": 3
}
```

**错误响应** (状态码: 404):
- 404: 帖子不存在

**示例**:
```bash
curl -X GET "http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000/comments?page=1&page_size=20"
```

---

### 12. 创建评论

**端点**: `POST /posts/:postId/comments`

**描述**: 在指定帖子上发表评论

**认证**: 必需 (Bearer Token)

**路径参数**:
- `postId` (string): 帖子 UUID

**请求参数**:
```json
{
  "content": "string (必填, 1-1000 字符)"
}
```

**成功响应** (状态码: 201):
```json
{
  "id": "uuid-string",
  "post_id": "uuid-string",
  "user_id": "uuid-string",
  "content": "新评论内容",
  "like_count": 0,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

**错误响应** (状态码: 400/401/404):
- 400: 请求格式错误
- 401: 未授权
- 404: 帖子不存在

**示例**:
```bash
curl -X POST http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "content": "这是一条评论"
  }'
```

---

### 13. 删除评论

**端点**: `DELETE /posts/:postId/comments/:commentId`

**描述**: 删除评论（仅评论作者可删除）

**认证**: 必需 (Bearer Token)

**路径参数**:
- `postId` (string): 帖子 UUID
- `commentId` (string): 评论 UUID

**成功响应** (状态码: 200):
```json
{
  "消息": "评论删除成功"
}
```

**错误响应** (状态码: 401/403/404):
- 401: 未授权
- 403: 无权限删除此评论
- 404: 评论不存在

**示例**:
```bash
curl -X DELETE http://localhost:8080/api/v1/posts/550e8400-e29b-41d4-a716-446655440000/comments/660e8400-e29b-41d4-a716-446655440000 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 其他接口

### 14. 健康检查

**端点**: `GET /health`

**描述**: 检查服务器是否正常运行

**认证**: 不需要

**成功响应** (状态码: 200):
```json
{
  "状态": "正常",
  "消息": "服务器运行正常"
}
```

**示例**:
```bash
curl -X GET http://localhost:8080/health
```

---

## 常见错误代码

| 代码 | 含义 | 原因 |
|------|------|------|
| 200 | OK | 请求成功 |
| 201 | Created | 资源创建成功 |
| 400 | Bad Request | 请求参数错误 |
| 401 | Unauthorized | 未授权或 Token 过期 |
| 403 | Forbidden | 无权限访问该资源 |
| 404 | Not Found | 资源不存在 |
| 409 | Conflict | 资源冲突（如用户已存在） |
| 500 | Internal Server Error | 服务器错误 |

---

## 认证说明

### JWT 令牌使用

1. 用户登录或注册后，服务器返回 JWT 令牌
2. 客户端需要在每个认证的请求中，通过 Authorization 请求头发送 JWT
3. 格式: `Authorization: Bearer <token>`
4. JWT 令牌有效期为 24 小时

### 令牌过期

- 如果收到 401 错误，表示 Token 已过期
- 需要重新登录获取新的 Token

---

## 速率限制

目前没有实现速率限制，但生产环境建议添加：
- 每个 IP 每分钟最多 100 个请求
- 认证用户每分钟最多 1000 个请求

---

## 最佳实践

1. **始终使用 HTTPS**: 在生产环境中，所有请求都应该通过 HTTPS
2. **安全存储 Token**: 不要在客户端代码中硬编码 Token
3. **处理错误**: 实现适当的错误处理和用户反馈
4. **使用分页**: 获取列表时总是使用分页，避免一次性加载过多数据
5. **缓存**: 实现客户端缓存以提高性能
6. **异步操作**: 所有网络请求都应该在后台线程进行


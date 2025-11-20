# Gin框架学习项目 - API文档

## 概述

本文档详细描述了Gin框架学习项目的所有API接口，包括请求参数、响应格式、错误处理等信息。

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **API版本**: v1
- **认证方式**: Bearer Token (JWT)
- **数据格式**: JSON
- **字符编码**: UTF-8

## 通用响应格式

### 成功响应

```json
{
    "code": 200,
    "message": "操作成功",
    "data": {
        // 具体数据
    }
}
```

### 错误响应

```json
{
    "code": 400,
    "message": "请求参数错误",
    "data": "详细的错误信息"
}
```

### 分页响应

```json
{
    "code": 200,
    "message": "获取成功",
    "data": {
        "page": 1,
        "size": 10,
        "total": 100,
        "total_pages": 10,
        "data": [
            // 数据列表
        ]
    }
}
```

## 认证接口

### 用户注册

**接口地址**: `POST /api/v1/register`

**接口描述**: 创建新用户账户

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| username | string | 是 | 用户名，3-20个字符 | johndoe |
| email | string | 是 | 邮箱地址 | john@example.com |
| password | string | 是 | 密码，至少6位 | password123 |
| first_name | string | 是 | 名字 | John |
| last_name | string | 是 | 姓氏 | Doe |
| age | int | 是 | 年龄，1-150 | 25 |

**请求示例**:

```json
{
    "username": "johndoe",
    "email": "john@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "age": 25
}
```

**响应示例**:

```json
{
    "code": 200,
    "message": "注册成功",
    "data": {
        "id": 3,
        "username": "johndoe",
        "email": "john@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "age": 25,
        "role": "user",
        "status": "active",
        "created_at": "2024-01-01T10:00:00Z",
        "updated_at": "2024-01-01T10:00:00Z"
    }
}
```

### 用户登录

**接口地址**: `POST /api/v1/login`

**接口描述**: 用户登录获取访问令牌

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| username | string | 是 | 用户名或邮箱 | johndoe |
| password | string | 是 | 密码 | password123 |

**请求示例**:

```json
{
    "username": "johndoe",
    "password": "password123"
}
```

**响应示例**:

```json
{
    "code": 200,
    "message": "登录成功",
    "data": {
        "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
        "user": {
            "id": 1,
            "username": "johndoe",
            "email": "john@example.com",
            "role": "user",
            "status": "active"
        }
    }
}
```

## 用户管理接口

### 获取用户列表

**接口地址**: `GET /api/v1/users`

**接口描述**: 获取用户列表（支持分页）

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| page | int | 否 | 页码，默认1 | 1 |
| size | int | 否 | 每页数量，默认10 | 10 |

**请求示例**:

```
GET /api/v1/users?page=1&size=10
```

**响应示例**:

```json
{
    "code": 200,
    "message": "获取成功",
    "data": {
        "page": 1,
        "size": 10,
        "total": 2,
        "total_pages": 1,
        "data": [
            {
                "id": 1,
                "username": "admin",
                "email": "admin@example.com",
                "first_name": "管理员",
                "last_name": "系统",
                "age": 30,
                "role": "admin",
                "status": "active",
                "created_at": "2024-01-01T10:00:00Z",
                "updated_at": "2024-01-01T10:00:00Z"
            },
            {
                "id": 2,
                "username": "user",
                "email": "user@example.com",
                "first_name": "测试",
                "last_name": "用户",
                "age": 25,
                "role": "user",
                "status": "active",
                "created_at": "2024-01-01T10:00:00Z",
                "updated_at": "2024-01-01T10:00:00Z"
            }
        ]
    }
}
```

### 获取用户详情

**接口地址**: `GET /api/v1/users/{id}`

**接口描述**: 根据用户ID获取用户详细信息

**路径参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| id | int | 是 | 用户ID | 1 |

**请求示例**:

```
GET /api/v1/users/1
```

**响应示例**:

```json
{
    "code": 200,
    "message": "获取成功",
    "data": {
        "id": 1,
        "username": "admin",
        "email": "admin@example.com",
        "first_name": "管理员",
        "last_name": "系统",
        "age": 30,
        "avatar": "",
        "role": "admin",
        "status": "active",
        "created_at": "2024-01-01T10:00:00Z",
        "updated_at": "2024-01-01T10:00:00Z"
    }
}
```

### 更新用户信息

**接口地址**: `PUT /api/v1/users/{id}`

**接口描述**: 更新指定用户的信息（需要认证）

**认证要求**: Bearer Token

**路径参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| id | int | 是 | 用户ID | 1 |

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| first_name | string | 否 | 名字 | John |
| last_name | string | 否 | 姓氏 | Doe |
| age | int | 否 | 年龄 | 26 |
| avatar | string | 否 | 头像URL | https://example.com/avatar.jpg |

**请求示例**:

```json
{
    "first_name": "更新后的名字",
    "age": 26
}
```

**响应示例**:

```json
{
    "code": 200,
    "message": "更新成功",
    "data": {
        "id": 1,
        "username": "admin",
        "email": "admin@example.com",
        "first_name": "更新后的名字",
        "last_name": "系统",
        "age": 26,
        "role": "admin",
        "status": "active",
        "created_at": "2024-01-01T10:00:00Z",
        "updated_at": "2024-01-01T11:00:00Z"
    }
}
```

### 删除用户

**接口地址**: `DELETE /api/v1/users/{id}`

**接口描述**: 删除指定的用户（需要认证）

**认证要求**: Bearer Token

**路径参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| id | int | 是 | 用户ID | 1 |

**请求示例**:

```
DELETE /api/v1/users/1
Authorization: Bearer <token>
```

**响应示例**:

```json
{
    "code": 200,
    "message": "删除成功",
    "data": null
}
```

## 管理员接口

### 管理员获取所有用户

**接口地址**: `GET /api/v1/admin/users`

**接口描述**: 管理员获取所有用户信息（无分页限制）

**认证要求**: Bearer Token + 管理员权限

**请求示例**:

```
GET /api/v1/admin/users
Authorization: Bearer <admin_token>
```

**响应示例**:

```json
{
    "code": 200,
    "message": "获取成功",
    "data": [
        {
            "id": 1,
            "username": "admin",
            "email": "admin@example.com",
            "role": "admin",
            "status": "active"
        },
        {
            "id": 2,
            "username": "user",
            "email": "user@example.com",
            "role": "user",
            "status": "active"
        }
    ]
}
```

### 管理员创建用户

**接口地址**: `POST /api/v1/admin/users`

**接口描述**: 管理员创建新用户

**认证要求**: Bearer Token + 管理员权限

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| username | string | 是 | 用户名 | newuser |
| email | string | 是 | 邮箱 | newuser@example.com |
| password | string | 是 | 密码 | password123 |
| first_name | string | 是 | 名字 | New |
| last_name | string | 是 | 姓氏 | User |
| age | int | 是 | 年龄 | 30 |
| role | string | 是 | 角色 | user |
| status | string | 否 | 状态 | active |

**请求示例**:

```json
{
    "username": "newuser",
    "email": "newuser@example.com",
    "password": "password123",
    "first_name": "New",
    "last_name": "User",
    "age": 30,
    "role": "user",
    "status": "active"
}
```

## 文件上传接口

### 单文件上传

**接口地址**: `POST /api/v1/upload`

**接口描述**: 上传单个文件

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| file | file | 是 | 上传的文件 |

**请求示例**:

```http
POST /api/v1/upload
Content-Type: multipart/form-data

file: <binary_data>
```

**响应示例**:

```json
{
    "code": 200,
    "message": "文件上传成功",
    "data": {
        "filename": "example.jpg",
        "size": 1024000,
        "path": "uploads/example.jpg",
        "message": "文件上传成功"
    }
}
```

### 多文件上传

**接口地址**: `POST /api/v1/uploads`

**接口描述**: 上传多个文件

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| files | file[] | 是 | 上传的文件列表 |

**请求示例**:

```http
POST /api/v1/uploads
Content-Type: multipart/form-data

files: <binary_data_1>
files: <binary_data_2>
```

**响应示例**:

```json
{
    "code": 200,
    "message": "文件上传成功",
    "data": {
        "count": 2,
        "files": [
            {
                "filename": "file1.jpg",
                "size": 1024000,
                "path": "uploads/file1.jpg"
            },
            {
                "filename": "file2.jpg",
                "size": 2048000,
                "path": "uploads/file2.jpg"
            }
        ]
    }
}
```

## 示例接口

### Hello World

**接口地址**: `GET /api/v1/hello`

**接口描述**: 返回Hello World消息

**响应示例**:

```json
{
    "code": 200,
    "message": "Hello World",
    "data": {
        "message": "Hello, Gin Framework!",
        "tips": "欢迎使用Gin框架学习项目"
    }
}
```

### 健康检查

**接口地址**: `GET /api/v1/ping`

**接口描述**: 检查服务器运行状态

**响应示例**:

```json
{
    "code": 200,
    "message": "健康检查通过",
    "data": {
        "status": "ok",
        "message": "服务器运行正常"
    }
}
```

### 回显请求

**接口地址**: `POST /api/v1/echo`

**接口描述**: 将请求的数据原样返回

**请求示例**:

```json
{
    "message": "测试消息",
    "data": {
        "key": "value"
    }
}
```

**响应示例**:

```json
{
    "code": 200,
    "message": "回显成功",
    "data": {
        "message": "测试消息",
        "data": {
            "key": "value"
        }
    }
}
```

## 演示接口

### 路径参数示例

**接口地址**: `GET /demo/params/{name}`

**接口描述**: 演示路径参数的获取

**路径参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| name | string | 是 | 名称参数 |

**请求示例**:

```
GET /demo/params/zhangsan
```

**响应示例**:

```json
{
    "code": 200,
    "message": "路径参数示例",
    "data": {
        "name": "zhangsan",
        "description": "这是一个路径参数示例",
        "tips": "路径参数通过URL路径传递，如 /demo/params/zhangsan"
    }
}
```

### 查询参数示例

**接口地址**: `GET /demo/query`

**接口描述**: 演示查询参数的获取

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| name | string | 否 | 姓名 | 张三 |
| age | int | 否 | 年龄 | 25 |
| city | string | 否 | 城市 | 北京 |

**请求示例**:

```
GET /demo/query?name=张三&age=25&city=北京
```

**响应示例**:

```json
{
    "code": 200,
    "message": "查询参数示例",
    "data": {
        "name": "张三",
        "age": "25",
        "city": "北京",
        "description": "这是一个查询参数示例",
        "tips": "查询参数通过URL的查询字符串传递，如 ?name=zhangsan&age=25&city=beijing"
    }
}
```

### 表单数据示例

**接口地址**: `POST /demo/form`

**接口描述**: 演示表单数据的处理

**请求参数**:

| 参数名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |
| email | string | 否 | 邮箱 |

**请求示例**:

```http
POST /demo/form
Content-Type: application/x-www-form-urlencoded

username=testuser&password=123456&email=test@example.com
```

**响应示例**:

```json
{
    "code": 200,
    "message": "表单数据示例",
    "data": {
        "username": "testuser",
        "password": "******",
        "email": "test@example.com",
        "description": "这是一个表单数据示例",
        "tips": "表单数据通过POST请求的body传递，Content-Type为application/x-www-form-urlencoded"
    }
}
```

### JSON数据示例

**接口地址**: `POST /demo/json`

**接口描述**: 演示JSON数据的处理

**请求示例**:

```json
{
    "username": "testuser",
    "age": 25,
    "email": "test@example.com"
}
```

**响应示例**:

```json
{
    "code": 200,
    "message": "JSON数据示例",
    "data": {
        "user": {
            "username": "testuser",
            "age": 25,
            "email": "test@example.com"
        },
        "description": "这是一个JSON数据示例",
        "tips": "JSON数据通过POST请求的body传递，Content-Type为application/json"
    }
}
```

## 错误代码说明

| 错误代码 | 说明 | 描述 |
|----------|------|------|
| 200 | 成功 | 请求处理成功 |
| 201 | 创建成功 | 资源创建成功 |
| 400 | 请求参数错误 | 请求参数格式或内容错误 |
| 401 | 认证失败 | 未提供认证信息或认证信息无效 |
| 403 | 权限不足 | 没有权限访问该资源 |
| 404 | 资源不存在 | 请求的资源不存在 |
| 413 | 请求实体过大 | 上传文件大小超过限制 |
| 429 | 请求过多 | 请求频率超过限制 |
| 500 | 服务器内部错误 | 服务器处理请求时发生错误 |
| 503 | 服务不可用 | 服务器暂时无法处理请求 |

## 认证说明

### JWT令牌格式

```
Authorization: Bearer <jwt_token>
```

### 令牌获取

通过登录接口获取JWT令牌：

```http
POST /api/v1/login
{
    "username": "username",
    "password": "password"
}
```

### 令牌使用

在需要认证的接口中，将令牌添加到请求头：

```http
GET /api/v1/users
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 令牌过期

JWT令牌默认24小时过期，过期后需要重新登录获取新令牌。

## 限制说明

### 请求频率限制

- 普通接口：每分钟最多100次请求
- 上传接口：每分钟最多10次请求
- 登录接口：每分钟最多5次请求

### 文件上传限制

- 单文件大小：最大10MB
- 多文件上传：一次最多5个文件
- 支持的文件格式：jpg, jpeg, png, gif, pdf, doc, docx

### 数据验证规则

- 用户名：3-20个字符，只能包含字母、数字、下划线
- 邮箱：必须是有效的邮箱格式
- 密码：至少6个字符
- 年龄：1-150之间的整数

## 版本更新

### v1.0.0 (2024-01-01)

- 初始版本发布
- 实现用户管理功能
- 实现文件上传功能
- 添加示例接口
- 集成Swagger文档

### 即将发布

- 邮件验证功能
- 密码重置功能
- 用户头像上传
- 更多的数据统计接口

## 联系支持

如有API使用问题，请通过以下方式联系：

- 提交Issue：[GitHub Issues](https://github.com/your-repo/issues)
- 邮件：support@example.com
- 文档：[在线文档](http://localhost:8080/docs)
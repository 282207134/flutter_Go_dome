# 最佳实践指南

本文档介绍了在 Flutter 和 Go 混合项目开发中应遵循的最佳实践。

## 目录

- [Go 后端最佳实践](#go-后端最佳实践)
- [Flutter 前端最佳实践](#flutter-前端最佳实践)
- [通用最佳实践](#通用最佳实践)
- [安全最佳实践](#安全最佳实践)
- [性能最佳实践](#性能最佳实践)

---

## Go 后端最佳实践

### 1. 代码组织

#### ✓ 推荐做法

```go
// 使用清晰的包结构
backend/
├── internal/
│   ├── config/      # 配置相关
│   ├── db/          # 数据库相关
│   ├── models/      # 数据模型
│   ├── handlers/    # HTTP 处理器
│   ├── middleware/  # 中间件
│   └── server/      # 服务器配置
└── main.go          # 入口文件
```

#### ✗ 避免做法

```go
// 不要把所有代码放在一个文件里
backend/
└── main.go  // 包含所有逻辑
```

### 2. 错误处理

#### ✓ 推荐做法

```go
// 使用包装错误，提供上下文
func GetUser(id string) (*User, error) {
    user := &User{}
    if err := db.First(user, "id = ?", id).Error; err != nil {
        return nil, fmt.Errorf("获取用户失败: %w", err)
    }
    return user, nil
}

// 在 Handler 中处理错误
func (h *UserHandler) GetUser(c *gin.Context) {
    user, err := h.getUserService(userID)
    if err != nil {
        h.logger.Error("获取用户失败", zap.Error(err))
        c.JSON(http.StatusNotFound, gin.H{"错误": "用户不存在"})
        return
    }
    c.JSON(http.StatusOK, user)
}
```

#### ✗ 避免做法

```go
// 忽略错误
if err := db.First(user).Error {
    // 什么也不做
}

// 直接返回原始错误，没有上下文
return nil, err
```

### 3. 日志记录

#### ✓ 推荐做法

```go
import "go.uber.org/zap"

// 使用结构化日志
logger.Info(
    "用户登录成功",
    zap.String("用户ID", userID),
    zap.String("用户名", username),
    zap.Time("时间", time.Now()),
)

logger.Error(
    "数据库查询失败",
    zap.Error(err),
    zap.String("查询", sqlQuery),
)
```

#### ✗ 避免做法

```go
// 使用 fmt.Println
fmt.Println("User login: " + username)

// 日志信息不清晰
log.Printf("err: %v", err)
```

### 4. 依赖注入

#### ✓ 推荐做法

```go
// 通过构造函数注入依赖
type UserHandler struct {
    db     *gorm.DB
    logger *zap.Logger
}

func NewUserHandler(db *gorm.DB, logger *zap.Logger) *UserHandler {
    return &UserHandler{db: db, logger: logger}
}

// 在服务器初始化时注入
authHandler := handlers.NewAuthHandler(db, logger)
userHandler := handlers.NewUserHandler(db, logger)
```

#### ✗ 避免做法

```go
// 使用全局变量
var globalDB *gorm.DB

type UserHandler struct{}

func (h *UserHandler) GetUser(c *gin.Context) {
    // 使用全局变量
    user := &User{}
    globalDB.First(user)
}
```

### 5. 请求参数验证

#### ✓ 推荐做法

```go
// 使用 struct tags 定义验证规则
type RegisterRequest struct {
    Username string `json:"username" binding:"required,min=3,max=32"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6,max=128"`
}

// 在 Handler 中
func (h *AuthHandler) Register(c *gin.Context) {
    var req RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.Warn("请求参数无效", zap.Error(err))
        c.JSON(http.StatusBadRequest, gin.H{"错误": "请求参数错误"})
        return
    }
}
```

#### ✗ 避免做法

```go
// 手动检查所有参数
username := c.PostForm("username")
if username == "" {
    // 错误处理
}
if len(username) < 3 {
    // 错误处理
}
```

### 6. 中间件的使用

#### ✓ 推荐做法

```go
// 为特定路由组应用中间件
protected := r.Group("/api/v1")
protected.Use(middleware.AuthMiddleware(secret, logger))
{
    protected.GET("/users/me", handlers.GetCurrentUser)
    protected.PUT("/users/me", handlers.UpdateProfile)
}

// 公开路由不需要认证
public := r.Group("/api/v1")
{
    public.GET("/posts", handlers.ListPosts)
    public.GET("/posts/:id", handlers.GetPost)
}
```

#### ✗ 避免做法

```go
// 对所有路由应用认证中间件
r.Use(middleware.AuthMiddleware(secret, logger))

// 然后在 Handler 中手动检查认证
func GetPost(c *gin.Context) {
    token := c.GetHeader("Authorization")
    // 手动验证 token...
}
```

### 7. 数据库查询

#### ✓ 推荐做法

```go
// 只查询需要的字段
user := &User{}
db.Select("id", "username", "email").First(user)

// 使用预加载处理关联数据
post := &Post{}
db.Preload("User").Preload("Comments").First(post)

// 使用分页
var posts []Post
offset := (page - 1) * pageSize
db.Offset(offset).Limit(pageSize).Find(&posts)

// 使用软删除
db.Where("status = ?", "published").Find(&posts)
```

#### ✗ 避免做法

```go
// 一次性加载所有数据
var posts []Post
db.Find(&posts)  // 可能加载数百万条记录

// 手动处理关联数据（N+1 查询问题）
for _, post := range posts {
    db.First(&post.User)  // 每次循环都查询一次
}
```

### 8. 密码处理

#### ✓ 推荐做法

```go
import "golang.org/x/crypto/bcrypt"

// 注册时加密密码
hashedPassword, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
)
if err != nil {
    return err
}
user.PasswordHash = string(hashedPassword)

// 登录时验证密码
err := bcrypt.CompareHashAndPassword(
    []byte(user.PasswordHash),
    []byte(password),
)
if err != nil {
    return errors.New("密码错误")
}
```

#### ✗ 避免做法

```go
// 存储明文密码
user.Password = password

// 使用不安全的加密
import "crypto/md5"
hash := md5.Sum([]byte(password))
```

---

## Flutter 前端最佳实践

### 1. 项目结构

#### ✓ 推荐做法

```
lib/
├── main.dart
└── src/
    ├── config/           # 配置相关
    ├── models/           # 数据模型
    ├── providers/        # 状态管理
    ├── routes/           # 路由配置
    ├── screens/          # UI 屏幕
    ├── widgets/          # 可重用小部件
    ├── services/         # 业务逻辑服务
    └── utils/            # 工具函数
```

#### ✗ 避免做法

```
lib/
├── main.dart
├── screens.dart
├── providers.dart
├── models.dart
└── ... (所有文件混在一起)
```

### 2. 状态管理

#### ✓ 推荐做法

```dart
// 使用 ChangeNotifier 和 Consumer
class AuthProvider extends ChangeNotifier {
    User? _user;
    String? _token;

    User? get user => _user;
    String? get token => _token;

    Future<bool> login(String username, String password) async {
        // 执行登录逻辑
        _user = user;
        _token = token;
        notifyListeners();
        return true;
    }
}

// 在 UI 中使用
Consumer<AuthProvider>(
    builder: (context, authProvider, _) {
        return Text(authProvider.user?.username ?? '未登录');
    },
)
```

#### ✗ 避免做法

```dart
// 使用全局变量
var globalUser;
var globalToken;

// 手动刷新 UI
setState(() {
    globalUser = user;
});

// 或者不管理状态
class HomeScreen extends StatelessWidget {
    @override
    Widget build(BuildContext context) {
        // 每次构建都重新获取数据
        return FutureBuilder(
            future: fetchUser(),
            builder: (context, snapshot) {},
        );
    }
}
```

### 3. HTTP 请求

#### ✓ 推荐做法

```dart
// 配置 Dio 实例
final dio = Dio(
    BaseOptions(
        baseUrl: ApiConfig.getBaseUrl(),
        connectTimeout: const Duration(seconds: 30),
        receiveTimeout: const Duration(seconds: 30),
    ),
);

// 添加请求/响应拦截器
dio.interceptors.add(
    InterceptorsWrapper(
        onRequest: (options, handler) {
            options.headers['Authorization'] = 'Bearer $token';
            return handler.next(options);
        },
        onError: (error, handler) {
            if (error.response?.statusCode == 401) {
                // Token 过期，登出
                logout();
            }
            return handler.next(error);
        },
    ),
);

// 在 Provider 中使用
Future<bool> login(String username, String password) async {
    try {
        final response = await _dio.post(
            '/auth/login',
            data: {'username': username, 'password': password},
        );
        _token = response.data['token'];
        notifyListeners();
        return true;
    } catch (e) {
        _errorMessage = _handleError(e);
        return false;
    }
}
```

#### ✗ 避免做法

```dart
// 在每个屏幕中创建新的 Dio 实例
final dio = Dio();
dio.get('http://localhost:8080/api/v1/users/me');

// 不处理错误
final response = await http.get(...);
final user = User.fromJson(response);

// 在 UI 中直接进行网络请求
class HomeScreen extends StatelessWidget {
    @override
    Widget build(BuildContext context) {
        return FutureBuilder(
            future: Dio().get('/api/v1/posts'),
            builder: (context, snapshot) {},
        );
    }
}
```

### 4. 数据模型

#### ✓ 推荐做法

```dart
// 使用 copyWith 方法便于数据更新
class User {
    final String id;
    final String username;
    final String? bio;

    User({
        required this.id,
        required this.username,
        this.bio,
    });

    // fromJson 和 toJson 方法
    factory User.fromJson(Map<String, dynamic> json) {
        return User(
            id: json['id'] as String,
            username: json['username'] as String,
            bio: json['bio'] as String?,
        );
    }

    // copyWith 方法
    User copyWith({
        String? id,
        String? username,
        String? bio,
    }) => User(
        id: id ?? this.id,
        username: username ?? this.username,
        bio: bio ?? this.bio,
    );
}

// 使用不可变的数据结构
const user = User(id: '123', username: 'john');
final updatedUser = user.copyWith(username: 'jane');
```

#### ✗ 避免做法

```dart
// 使用可变的数据结构
class User {
    String id;
    String username;
    String? bio;
}

// 直接修改
user.username = 'jane';
```

### 5. 路由导航

#### ✓ 推荐做法

```dart
// 使用 GoRouter 配置路由
final router = GoRouter(
    redirect: (context, state) {
        final auth = context.read<AuthProvider>();
        if (!auth.isAuthenticated && state.matchedLocation != '/login') {
            return '/login';
        }
        return null;
    },
    routes: [
        GoRoute(
            path: '/',
            builder: (context, state) => const HomeScreen(),
        ),
        GoRoute(
            path: '/post/:id',
            builder: (context, state) {
                final postId = state.pathParameters['id']!;
                return PostDetailScreen(postId: postId);
            },
        ),
    ],
);

// 导航
context.go('/post/$postId');
context.push('/profile');
```

#### ✗ 避免做法

```dart
// 使用 Navigator.of(context).push
Navigator.of(context).push(
    MaterialPageRoute(builder: (_) => PostDetailScreen()),
);

// 手动检查认证
if (isAuthenticated) {
    Navigator.of(context).pushReplacementNamed('/home');
} else {
    Navigator.of(context).pushReplacementNamed('/login');
}
```

### 6. 错误处理

#### ✓ 推荐做法

```dart
// 在 Provider 中处理错误
Future<bool> login(String username, String password) async {
    try {
        // 执行登录
        return true;
    } on DioException catch (e) {
        if (e.response?.statusCode == 401) {
            _errorMessage = '用户名或密码错误';
        } else {
            _errorMessage = e.message ?? '网络错误';
        }
        return false;
    } catch (e) {
        _errorMessage = '未知错误';
        return false;
    }
}

// 在 UI 中显示错误
Consumer<AuthProvider>(
    builder: (context, authProvider, _) {
        if (authProvider.errorMessage != null) {
            return Text(
                '错误: ${authProvider.errorMessage}',
                style: const TextStyle(color: Colors.red),
            );
        }
        return const SizedBox.shrink();
    },
)
```

#### ✗ 避免做法

```dart
// 忽略错误
try {
    final response = await dio.get('/api/v1/users/me');
} catch (e) {
    // 什么也不做
}

// 显示详细的错误堆栈
ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(content: Text(e.toString())),
);
```

### 7. 本地存储

#### ✓ 推荐做法

```dart
import 'package:shared_preferences/shared_preferences.dart';

// 保存 Token
final prefs = await SharedPreferences.getInstance();
await prefs.setString('auth_token', token);

// 读取 Token
final token = prefs.getString('auth_token');

// 删除数据
await prefs.remove('auth_token');

// 在 AuthProvider 中管理
class AuthProvider extends ChangeNotifier {
    final SharedPreferences _prefs;

    AuthProvider(this._prefs) {
        _loadStoredToken();
    }

    Future<void> _loadStoredToken() async {
        _token = _prefs.getString('auth_token');
        if (_token != null) {
            await _getCurrentUser();
        }
    }
}
```

#### ✗ 避免做法

```dart
// 存储敏感信息在不安全的位置
class MyApp extends StatelessWidget {
    static String? token;

    @override
    Widget build(BuildContext context) {
        return MaterialApp(
            home: HomeScreen(),
        );
    }
}

// 每次使用都重新读取
final prefs = await SharedPreferences.getInstance();
final token = prefs.getString('auth_token');
```

### 8. 代码注释

#### ✓ 推荐做法

```dart
/// 用户认证提供程序
/// 管理用户的登录/登出状态和认证信息
class AuthProvider extends ChangeNotifier {
    /// 从 SharedPreferences 加载已保存的令牌
    /// 并尝试恢复用户会话
    Future<void> _loadStoredToken() async {
        _token = _prefs.getString('auth_token');
        if (_token != null) {
            await _getCurrentUser();
        }
    }

    /// 用户登录
    /// 
    /// 参数:
    ///   - username: 用户名或邮箱
    ///   - password: 密码
    /// 
    /// 返回: 是否成功
    Future<bool> login({
        required String username,
        required String password,
    }) async {
        // 实现登录逻辑
    }
}
```

#### ✗ 避免做法

```dart
class AuthProvider extends ChangeNotifier {
    // 加载 token
    Future<void> _loadStoredToken() async {
        // TODO: 实现这个方法
    }

    // 登录
    Future<bool> login(u, p) async {
        // 登录逻辑
    }
}
```

---

## 通用最佳实践

### 1. 版本控制

#### ✓ 推荐做法

```
提交信息格式: 类型(范围): 描述

示例:
feat(auth): 添加用户登录功能
fix(post): 修复帖子删除出现的 bug
docs(api): 更新 API 文档
refactor(db): 重构数据库查询逻辑
test(handlers): 添加用户处理器的单元测试
```

#### ✗ 避免做法

```
"update"
"fix bug"
"修复"
"1"
```

### 2. 代码审查

#### ✓ 推荐做法

- 所有代码都应该通过代码审查
- 至少一个其他开发者审查
- 检查:
  - 代码质量和风格
  - 安全漏洞
  - 性能问题
  - 测试覆盖率

#### ✗ 避免做法

- 直接推送到 main 分支
- 不经过审查就合并
- 忽视审查意见

### 3. 测试

#### ✓ 推荐做法

```go
// Go 单元测试
func TestGetUser(t *testing.T) {
    userID := "test-id"
    user, err := GetUser(userID)
    if err != nil {
        t.Fatalf("获取用户失败: %v", err)
    }
    if user.ID != userID {
        t.Errorf("用户 ID 不匹配")
    }
}
```

```dart
// Flutter 单元测试
void main() {
    test('AuthProvider.login 应该成功登录', () async {
        final auth = AuthProvider(mockPrefs);
        final result = await auth.login(
            username: 'testuser',
            password: 'password123',
        );
        expect(result, true);
        expect(auth.isAuthenticated, true);
    });
}
```

#### ✗ 避免做法

- 不写测试
- 只进行手动测试
- 测试覆盖率过低

---

## 安全最佳实践

### 1. 敏感信息管理

#### ✓ 推荐做法

```
- 使用环境变量存储密钥
- .env 文件不提交到版本控制
- 生产环境使用密钥管理系统（如 AWS Secrets Manager）
```

#### 示例配置文件 (.env)

```
PORT=8080
DB_PATH=./app.db
JWT_SECRET=your-very-secure-secret-key-change-in-production
ENVIRONMENT=dev
```

### 2. HTTPS/TLS

#### ✓ 推荐做法

- 生产环境必须使用 HTTPS
- 获取 SSL 证书（Let's Encrypt）
- 配置 HSTS 头部

### 3. 输入验证

#### ✓ 推荐做法

- 总是验证用户输入
- 在客户端和服务器端都进行验证
- 使用白名单而不是黑名单

### 4. 认证和授权

#### ✓ 推荐做法

- 使用 JWT 进行无状态认证
- 实现刷新令牌机制
- 验证权限（谁可以删除该帖子）

---

## 性能最佳实践

### 后端

#### 1. 数据库查询优化

```go
// ✓ 使用分页
offset := (page - 1) * pageSize
results := db.Offset(offset).Limit(pageSize).Find(&posts)

// ✓ 使用预加载减少查询次数
db.Preload("User").Find(&posts)

// ✗ 避免 N+1 查询
for _, post := range posts {
    db.First(&post.User)  // 每次循环都查询
}
```

#### 2. 缓存

```go
// 添加 Redis 缓存
cache := redis.NewClient(...)

// 检查缓存
postJSON, err := cache.Get(ctx, fmt.Sprintf("post:%s", postID)).Result()
if err == nil {
    return json.Unmarshal([]byte(postJSON), &post)
}

// 数据库不存在时，缓存结果
cache.Set(ctx, fmt.Sprintf("post:%s", postID), postJSON, 1*time.Hour)
```

### 前端

#### 1. 列表虚拟化

```dart
// 对于大列表，使用虚拟化
ListView.builder(
    itemCount: items.length,
    itemBuilder: (context, index) => Item(items[index]),
)
```

#### 2. 图片优化

```dart
// 使用缓存图片
Image.network(
    url,
    cacheHeight: 200,
    cacheWidth: 200,
)
```

#### 3. 状态缓存

```dart
// Provider 中缓存数据
class PostProvider extends ChangeNotifier {
    List<Post> _posts = [];

    Future<bool> loadPosts() async {
        final response = await _dio.get('/posts');
        _posts = (response.data['items'] as List)
            .map((item) => Post.fromJson(item))
            .toList();
        notifyListeners();
        return true;
    }
}
```

---

## 文档最佳实践

### 1. 代码注释

- 解释"为什么"而不是"是什么"
- 对复杂的逻辑添加详细注释
- 保持注释与代码同步

### 2. API 文档

- 为所有 API 端点编写文档
- 包含请求/响应示例
- 列出可能的错误和状态码

### 3. README

- 项目概览
- 快速开始指南
- 开发环境设置
- 常见问题解答

---

## 总结清单

### 开发前
- [ ] 理解需求和设计
- [ ] 规划项目结构
- [ ] 设置开发环境

### 开发中
- [ ] 遵循代码风格指南
- [ ] 编写清晰的代码和注释
- [ ] 实现错误处理
- [ ] 进行单元测试

### 开发后
- [ ] 代码审查
- [ ] 集成测试
- [ ] 性能测试
- [ ] 安全审计
- [ ] 文档更新
- [ ] 部署验证


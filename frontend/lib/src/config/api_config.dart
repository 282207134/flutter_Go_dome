/// API 配置类
/// 包含所有 API 相关的配置信息
class ApiConfig {
  /// API 基础 URL
  /// 如果 API 在本地运行，使用 localhost
  /// 对于真实设备，使用实际的服务器 IP
  static const String _baseUrl = 'http://localhost:8080/api/v1';

  /// 当前基础 URL
  static String? _currentBaseUrl;

  /// API 响应超时时间（毫秒）
  static const int connectionTimeout = 30000;

  /// 读取超时时间（毫秒）
  static const int receiveTimeout = 30000;

  /// 初始化 API 配置
  /// 这个方法应该在应用程序启动时调用
  static void initialize() {
    _currentBaseUrl = _baseUrl;
  }

  /// 获取当前基础 URL
  static String getBaseUrl() {
    return _currentBaseUrl ?? _baseUrl;
  }

  /// 获取健康检查端点
  static String getHealthCheckUrl() {
    return '${getBaseUrl()}/../health';
  }

  // ============ 认证相关端点 ============

  /// 用户注册端点
  static String get registerUrl => '${getBaseUrl()}/auth/register';

  /// 用户登录端点
  static String get loginUrl => '${getBaseUrl()}/auth/login';

  // ============ 用户相关端点 ============

  /// 获取当前用户信息端点
  static String get getCurrentUserUrl => '${getBaseUrl()}/users/me';

  /// 更新用户档案端点
  static String get updateProfileUrl => '${getBaseUrl()}/users/me';

  /// 获取指定用户信息端点
  /// 使用格式: ${ApiConfig.getUserUrl(userId)}
  static String getUserUrl(String userId) => '${getBaseUrl()}/users/$userId';

  // ============ 帖子相关端点 ============

  /// 获取帖子列表端点
  static String get listPostsUrl => '${getBaseUrl()}/posts';

  /// 获取帖子详情端点
  /// 使用格式: ${ApiConfig.getPostUrl(postId)}
  static String getPostUrl(String postId) => '${getBaseUrl()}/posts/$postId';

  /// 创建帖子端点
  static String get createPostUrl => '${getBaseUrl()}/posts';

  /// 更新帖子端点
  /// 使用格式: ${ApiConfig.updatePostUrl(postId)}
  static String updatePostUrl(String postId) => '${getBaseUrl()}/posts/$postId';

  /// 删除帖子端点
  /// 使用格式: ${ApiConfig.deletePostUrl(postId)}
  static String deletePostUrl(String postId) => '${getBaseUrl()}/posts/$postId';

  // ============ 评论相关端点 ============

  /// 获取评论列表端点
  /// 使用格式: ${ApiConfig.listCommentsUrl(postId)}
  static String listCommentsUrl(String postId) => '${getBaseUrl()}/posts/$postId/comments';

  /// 创建评论端点
  /// 使用格式: ${ApiConfig.createCommentUrl(postId)}
  static String createCommentUrl(String postId) => '${getBaseUrl()}/posts/$postId/comments';

  /// 删除评论端点
  /// 使用格式: ${ApiConfig.deleteCommentUrl(postId, commentId)}
  static String deleteCommentUrl(String postId, String commentId) =>
      '${getBaseUrl()}/posts/$postId/comments/$commentId';
}

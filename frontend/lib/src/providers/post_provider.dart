import 'package:flutter/material.dart';
import 'package:dio/dio.dart';

import '../config/api_config.dart';
import '../models/post_model.dart';

/// 帖子提供程序
/// 管理帖子数据和操作
class PostProvider extends ChangeNotifier {
  /// Dio HTTP 客户端
  late Dio _dio;

  /// 帖子列表
  List<Post> _posts = [];

  /// 当前帖子详情
  Post? _currentPost;

  /// 是否加载中
  bool _isLoading = false;

  /// 是否有错误
  String? _errorMessage;

  /// 当前页码
  int _currentPage = 1;

  /// 总页数
  int _totalPages = 1;

  /// 每页数量
  final int _pageSize = 10;

  /// 构造函数
  PostProvider() {
    _initDio();
  }

  // ============ Getters ============

  /// 获取帖子列表
  List<Post> get posts => _posts;

  /// 获取当前帖子详情
  Post? get currentPost => _currentPost;

  /// 是否加载中
  bool get isLoading => _isLoading;

  /// 获取错误消息
  String? get errorMessage => _errorMessage;

  /// 获取当前页码
  int get currentPage => _currentPage;

  /// 获取总页数
  int get totalPages => _totalPages;

  // ============ 初始化方法 ============

  /// 初始化 Dio 配置
  void _initDio() {
    _dio = Dio(
      BaseOptions(
        baseUrl: ApiConfig.getBaseUrl(),
        connectTimeout: const Duration(
          milliseconds: ApiConfig.connectionTimeout,
        ),
        receiveTimeout: const Duration(
          milliseconds: ApiConfig.receiveTimeout,
        ),
      ),
    );
  }

  /// 设置认证令牌
  /// 参数:
  ///   - token: JWT 令牌
  void setAuthToken(String? token) {
    if (token != null) {
      _dio.options.headers['Authorization'] = 'Bearer $token';
    } else {
      _dio.options.headers.remove('Authorization');
    }
  }

  // ============ 帖子列表操作 ============

  /// 加载帖子列表（分页）
  /// 参数:
  ///   - page: 页码（默认为 1）
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> loadPosts({int page = 1}) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.get(
        '/posts',
        queryParameters: {
          'page': page,
          'page_size': _pageSize,
        },
      );

      final data = response.data;
      _posts = (data['items'] as List)
          .map((item) => Post.fromJson(item))
          .toList();
      _currentPage = page;
      _totalPages = data['total_pages'] ?? 1;

      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  /// 加载下一页
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> loadNextPage() async {
    if (_currentPage < _totalPages) {
      return await loadPosts(page: _currentPage + 1);
    }
    return false;
  }

  /// 刷新帖子列表
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> refreshPosts() async {
    _currentPage = 1;
    return await loadPosts(page: 1);
  }

  // ============ 帖子详情操作 ============

  /// 获取帖子详情
  /// 参数:
  ///   - postId: 帖子 ID
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> getPost(String postId) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.get('/posts/$postId');
      _currentPost = Post.fromJson(response.data);

      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  // ============ 帖子创建/更新/删除 ============

  /// 创建新帖子
  /// 参数:
  ///   - title: 帖子标题
  ///   - content: 帖子内容
  ///   - status: 帖子状态（可选，默认为 'draft'）
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> createPost({
    required String title,
    required String content,
    String status = 'draft',
  }) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.post(
        '/posts',
        data: {
          'title': title,
          'content': content,
          'status': status,
        },
      );

      // 如果是新发布的帖子，添加到列表前面
      if (status == 'published') {
        _posts.insert(0, Post.fromJson(response.data));
      }

      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  /// 更新帖子
  /// 参数:
  ///   - postId: 帖子 ID
  ///   - title: 新标题（可选）
  ///   - content: 新内容（可选）
  ///   - status: 新状态（可选）
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> updatePost({
    required String postId,
    String? title,
    String? content,
    String? status,
  }) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.put(
        '/posts/$postId',
        data: {
          if (title != null) 'title': title,
          if (content != null) 'content': content,
          if (status != null) 'status': status,
        },
      );

      // 更新列表中的帖子
      final index = _posts.indexWhere((p) => p.id == postId);
      if (index != -1) {
        _posts[index] = Post.fromJson(response.data);
      }

      // 如果当前帖子是这个，也更新它
      if (_currentPost?.id == postId) {
        _currentPost = Post.fromJson(response.data);
      }

      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  /// 删除帖子
  /// 参数:
  ///   - postId: 帖子 ID
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> deletePost(String postId) async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      await _dio.delete('/posts/$postId');

      // 从列表中移除帖子
      _posts.removeWhere((p) => p.id == postId);

      // 如果当前帖子是这个，清除它
      if (_currentPost?.id == postId) {
        _currentPost = null;
      }

      _isLoading = false;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _isLoading = false;
      notifyListeners();
      return false;
    }
  }

  // ============ 辅助方法 ============

  /// 处理错误信息
  /// 参数:
  ///   - error: 错误对象
  /// 返回:
  ///   - String: 错误消息
  String _handleError(dynamic error) {
    if (error is DioException) {
      if (error.response?.data != null) {
        if (error.response!.data is Map) {
          return error.response!.data['错误'] ?? '发生错误';
        }
      }
      return error.message ?? '网络错误';
    }
    return '未知错误';
  }
}

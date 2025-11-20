import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:dio/dio.dart';

import '../config/api_config.dart';
import '../models/user_model.dart';

/// 认证状态枚举
enum AuthState {
  /// 未认证
  unauthenticated,

  /// 认证中
  authenticating,

  /// 已认证
  authenticated,

  /// 错误
  error,
}

/// 认证提供程序
/// 管理用户认证状态和操作
class AuthProvider extends ChangeNotifier {
  /// 共享首选项实例
  final SharedPreferences _prefs;

  /// Dio HTTP 客户端
  late Dio _dio;

  /// 当前认证状态
  AuthState _state = AuthState.unauthenticated;

  /// 当前登录的用户
  User? _user;

  /// JWT 令牌
  String? _token;

  /// 错误消息
  String? _errorMessage;

  /// 构造函数
  AuthProvider(this._prefs) {
    _initDio();
    _loadStoredToken();
  }

  // ============ Getters ============

  /// 获取当前认证状态
  AuthState get state => _state;

  /// 获取当前用户
  User? get user => _user;

  /// 获取 JWT 令牌
  String? get token => _token;

  /// 获取错误消息
  String? get errorMessage => _errorMessage;

  /// 是否已认证
  bool get isAuthenticated => _state == AuthState.authenticated;

  /// 是否正在认证
  bool get isAuthenticating => _state == AuthState.authenticating;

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

  /// 从本地存储加载已保存的令牌
  Future<void> _loadStoredToken() async {
    _token = _prefs.getString('auth_token');
    if (_token != null) {
      // 尝试获取当前用户信息
      await _getCurrentUser();
    }
  }

  // ============ 认证方法 ============

  /// 用户注册
  /// 参数:
  ///   - username: 用户名
  ///   - email: 邮箱地址
  ///   - password: 密码
  ///   - nickname: 昵称（可选）
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> register({
    required String username,
    required String email,
    required String password,
    String? nickname,
  }) async {
    _state = AuthState.authenticating;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.post(
        '/auth/register',
        data: {
          'username': username,
          'email': email,
          'password': password,
          if (nickname != null) 'nickname': nickname,
        },
      );

      _token = response.data['token'];
      _user = User.fromJson(response.data['user']);

      // 保存令牌到本地存储
      await _prefs.setString('auth_token', _token!);

      _state = AuthState.authenticated;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _state = AuthState.error;
      notifyListeners();
      return false;
    }
  }

  /// 用户登录
  /// 参数:
  ///   - username: 用户名或邮箱
  ///   - password: 密码
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> login({
    required String username,
    required String password,
  }) async {
    _state = AuthState.authenticating;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await _dio.post(
        '/auth/login',
        data: {
          'username': username,
          'password': password,
        },
      );

      _token = response.data['token'];
      _user = User.fromJson(response.data['user']);

      // 保存令牌到本地存储
      await _prefs.setString('auth_token', _token!);

      _state = AuthState.authenticated;
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
      _state = AuthState.error;
      notifyListeners();
      return false;
    }
  }

  /// 登出
  /// 清除本地存储的令牌和用户信息
  Future<void> logout() async {
    _token = null;
    _user = null;
    _state = AuthState.unauthenticated;
    _errorMessage = null;

    // 从本地存储删除令牌
    await _prefs.remove('auth_token');
    notifyListeners();
  }

  // ============ 用户相关方法 ============

  /// 获取当前用户信息
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> _getCurrentUser() async {
    try {
      // 设置授权令牌
      _dio.options.headers['Authorization'] = 'Bearer $_token';

      final response = await _dio.get('/users/me');
      _user = User.fromJson(response.data);
      _state = AuthState.authenticated;
      notifyListeners();
      return true;
    } catch (e) {
      // 如果获取失败，可能是令牌过期
      await logout();
      return false;
    }
  }

  /// 更新用户档案
  /// 参数:
  ///   - nickname: 昵称（可选）
  ///   - avatar: 头像 URL（可选）
  ///   - bio: 简介（可选）
  /// 返回:
  ///   - bool: 是否成功
  Future<bool> updateProfile({
    String? nickname,
    String? avatar,
    String? bio,
  }) async {
    if (!isAuthenticated) {
      _errorMessage = '未认证';
      return false;
    }

    try {
      // 设置授权令牌
      _dio.options.headers['Authorization'] = 'Bearer $_token';

      final response = await _dio.put(
        '/users/me',
        data: {
          if (nickname != null) 'nickname': nickname,
          if (avatar != null) 'avatar': avatar,
          if (bio != null) 'bio': bio,
        },
      );

      _user = User.fromJson(response.data);
      notifyListeners();
      return true;
    } catch (e) {
      _errorMessage = _handleError(e);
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

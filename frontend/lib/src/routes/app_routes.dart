import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';

import '../providers/auth_provider.dart';
import '../screens/home_screen.dart';
import '../screens/login_screen.dart';
import '../screens/register_screen.dart';
import '../screens/profile_screen.dart';

/// 应用路由配置
class AppRoutes {
  /// 私有构造函数，防止实例化
  AppRoutes._();

  /// 路由路径常量
  static const String home = '/';
  static const String login = '/login';
  static const String register = '/register';
  static const String profile = '/profile';
  static const String postDetail = '/post/:id';

  /// GoRouter 实例
  static final router = GoRouter(
    /// 用于调试日志
    debugLogDiagnostics: true,

    /// 路由监听器
    redirect: (context, state) {
      /// 从 AuthProvider 中获取认证状态
      final auth = context.read<AuthProvider>();

      /// 如果是登录或注册页面，无论认证状态如何都允许访问
      if (state.matchedLocation == login || state.matchedLocation == register) {
        /// 如果已认证，重定向到首页
        if (auth.isAuthenticated) {
          return home;
        }
        return null;
      }

      /// 如果不是登录或注册页面，检查是否已认证
      if (!auth.isAuthenticated) {
        /// 未认证，重定向到登录页面
        return login;
      }

      /// 已认证，继续导航
      return null;
    },

    /// 路由列表
    routes: [
      /// 首页路由
      GoRoute(
        path: home,
        name: 'home',
        builder: (context, state) => const HomeScreen(),
      ),

      /// 登录页面路由
      GoRoute(
        path: login,
        name: 'login',
        builder: (context, state) => const LoginScreen(),
      ),

      /// 注册页面路由
      GoRoute(
        path: register,
        name: 'register',
        builder: (context, state) => const RegisterScreen(),
      ),

      /// 用户档案页面路由
      GoRoute(
        path: profile,
        name: 'profile',
        builder: (context, state) => const ProfileScreen(),
      ),

      /// 帖子详情页面路由
      GoRoute(
        path: postDetail,
        name: 'postDetail',
        builder: (context, state) {
          /// 从路由参数中获取帖子 ID
          final postId = state.pathParameters['id']!;
          return PostDetailScreen(postId: postId);
        },
      ),
    ],
  );
}

/// 占位符屏幕，实际应用中应该替换为真实的界面
class PostDetailScreen extends StatelessWidget {
  final String postId;

  const PostDetailScreen({required this.postId, Key? key}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('帖子详情')),
      body: Center(
        child: Text('帖子 ID: $postId'),
      ),
    );
  }
}

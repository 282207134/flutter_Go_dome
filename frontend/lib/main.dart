import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'src/config/api_config.dart';
import 'src/providers/auth_provider.dart';
import 'src/providers/post_provider.dart';
import 'src/routes/app_routes.dart';
import 'src/theme/app_theme.dart';

/// 应用程序入口点
/// 在这里初始化所有必要的配置和提供程序
void main() async {
  // 确保 Flutter 绑定已初始化
  WidgetsFlutterBinding.ensureInitialized();

  // 初始化共享首选项
  final prefs = await SharedPreferences.getInstance();

  // 初始化 API 配置
  ApiConfig.initialize();

  runApp(
    MultiProvider(
      providers: [
        // 认证提供程序
        ChangeNotifierProvider<AuthProvider>(
          create: (_) => AuthProvider(prefs),
        ),
        // 帖子提供程序
        ChangeNotifierProxyProvider<AuthProvider, PostProvider>(
          create: (_) => PostProvider(),
          update: (_, authProvider, postProvider) {
            postProvider?.setAuthToken(authProvider.token);
            return postProvider ?? PostProvider();
          },
        ),
      ],
      child: const MyApp(),
    ),
  );
}

/// 应用程序主类
class MyApp extends StatelessWidget {
  const MyApp({Key? key}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'Flutter & Go 混合项目',
      theme: AppTheme.lightTheme,
      darkTheme: AppTheme.darkTheme,
      routerConfig: AppRoutes.router,
    );
  }
}

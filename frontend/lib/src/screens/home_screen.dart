import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:go_router/go_router.dart';

import '../models/post_model.dart';
import '../providers/auth_provider.dart';
import '../providers/post_provider.dart';

/// 首页屏幕
/// 显示帖子列表和基本功能
class HomeScreen extends StatefulWidget {
  const HomeScreen({Key? key}) : super(key: key);

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  @override
  void initState() {
    super.initState();
    // 在初始化时加载帖子列表
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<PostProvider>().loadPosts();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('首页'),
        actions: [
          // 用户档案按钮
          IconButton(
            icon: const Icon(Icons.person),
            onPressed: () => context.go('/profile'),
          ),
          // 登出按钮
          IconButton(
            icon: const Icon(Icons.logout),
            onPressed: () {
              context.read<AuthProvider>().logout();
              if (mounted) {
                context.go('/login');
              }
            },
          ),
        ],
      ),
      body: Consumer2<AuthProvider, PostProvider>(
        builder: (context, authProvider, postProvider, _) {
          // 如果正在加载，显示加载指示器
          if (postProvider.isLoading && postProvider.posts.isEmpty) {
            return const Center(
              child: CircularProgressIndicator(),
            );
          }

          // 如果发生错误，显示错误消息
          if (postProvider.errorMessage != null) {
            return Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Text('发生错误: ${postProvider.errorMessage}'),
                  const SizedBox(height: 16),
                  ElevatedButton(
                    onPressed: () => postProvider.refreshPosts(),
                    child: const Text('重试'),
                  ),
                ],
              ),
            );
          }

          // 如果没有帖子，显示提示信息
          if (postProvider.posts.isEmpty) {
            return Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  const Icon(
                    Icons.article_outlined,
                    size: 64,
                    color: Colors.grey,
                  ),
                  const SizedBox(height: 16),
                  const Text('暂无帖子'),
                  const SizedBox(height: 16),
                  ElevatedButton(
                    onPressed: () => postProvider.refreshPosts(),
                    child: const Text('刷新'),
                  ),
                ],
              ),
            );
          }

          // 显示帖子列表
          return RefreshIndicator(
            onRefresh: () => postProvider.refreshPosts(),
            child: ListView.builder(
              itemCount: postProvider.posts.length + (postProvider.currentPage < postProvider.totalPages ? 1 : 0),
              itemBuilder: (context, index) {
                // 最后一项是加载更多按钮
                if (index == postProvider.posts.length) {
                  return Padding(
                    padding: const EdgeInsets.all(16),
                    child: Center(
                      child: postProvider.isLoading
                          ? const CircularProgressIndicator()
                          : ElevatedButton(
                              onPressed: () => postProvider.loadNextPage(),
                              child: const Text('加载更多'),
                            ),
                    ),
                  );
                }

                final post = postProvider.posts[index];
                return _PostCard(post: post);
              },
            ),
          );
        },
      ),
      // 创建帖子按钮
      floatingActionButton: FloatingActionButton(
        onPressed: () {
          // 打开创建帖子对话框
          _showCreatePostDialog(context);
        },
        tooltip: '创建帖子',
        child: const Icon(Icons.add),
      ),
    );
  }

  /// 显示创建帖子对话框
  void _showCreatePostDialog(BuildContext context) {
    final titleController = TextEditingController();
    final contentController = TextEditingController();

    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('创建新帖子'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: titleController,
              decoration: const InputDecoration(
                hintText: '帖子标题',
                border: OutlineInputBorder(),
              ),
              maxLines: 1,
            ),
            const SizedBox(height: 16),
            TextField(
              controller: contentController,
              decoration: const InputDecoration(
                hintText: '帖子内容',
                border: OutlineInputBorder(),
              ),
              maxLines: 5,
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('取消'),
          ),
          ElevatedButton(
            onPressed: () async {
              final success = await context.read<PostProvider>().createPost(
                    title: titleController.text,
                    content: contentController.text,
                    status: 'published',
                  );

              if (mounted) {
                Navigator.pop(context);
                if (success) {
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(content: Text('帖子创建成功')),
                  );
                } else {
                  ScaffoldMessenger.of(context).showSnackBar(
                    SnackBar(
                      content: Text(
                        '创建失败: ${context.read<PostProvider>().errorMessage}',
                      ),
                    ),
                  );
                }
              }
            },
            child: const Text('创建'),
          ),
        ],
      ),
    );
  }
}

/// 帖子卡片组件
class _PostCard extends StatelessWidget {
  final Post post;

  const _PostCard({
    required this.post,
    Key? key,
  }) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: InkWell(
        onTap: () => context.go('/post/${post.id}'),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // 标题
              Text(
                post.title,
                style: Theme.of(context).textTheme.titleLarge,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: 8),
              // 内容预览
              Text(
                post.content,
                style: Theme.of(context).textTheme.bodyMedium,
                maxLines: 3,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: 12),
              // 元信息
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text(
                    '作者: ${post.user?.username ?? "未知"}',
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                  Row(
                    children: [
                      const Icon(Icons.visibility, size: 16),
                      const SizedBox(width: 4),
                      Text('${post.viewCount}'),
                      const SizedBox(width: 16),
                      const Icon(Icons.favorite, size: 16),
                      const SizedBox(width: 4),
                      Text('${post.likeCount}'),
                    ],
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

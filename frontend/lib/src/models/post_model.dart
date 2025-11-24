import 'user_model.dart';

/// 帖子模型
/// 表示应用程序中的帖子
class Post {
  /// 帖子唯一标识
  final String id;

  /// 发布者 ID
  final String userId;

  /// 帖子标题
  final String title;

  /// 帖子内容
  final String content;

  /// 帖子状态 (draft, published, archived)
  final String status;

  /// 点赞数
  final int likeCount;

  /// 浏览数
  final int viewCount;

  /// 创建时间
  final DateTime? createdAt;

  /// 最后更新时间
  final DateTime? updatedAt;

  /// 发布者信息（可选）
  final User? user;

  /// 构造函数
  Post({
    required this.id,
    required this.userId,
    required this.title,
    required this.content,
    this.status = 'draft',
    this.likeCount = 0,
    this.viewCount = 0,
    this.createdAt,
    this.updatedAt,
    this.user,
  });

  /// 从 JSON 创建 Post 对象
  /// 参数:
  ///   - json: JSON 映射对象
  /// 返回:
  ///   - Post: 新创建的 Post 对象
  factory Post.fromJson(Map<String, dynamic> json) {
    return Post(
      id: json['id'] as String? ?? '',
      userId: json['user_id'] as String? ?? '',
      title: json['title'] as String? ?? '',
      content: json['content'] as String? ?? '',
      status: json['status'] as String? ?? 'draft',
      likeCount: json['like_count'] as int? ?? 0,
      viewCount: json['view_count'] as int? ?? 0,
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at'] as String)
          : null,
      updatedAt: json['updated_at'] != null
          ? DateTime.tryParse(json['updated_at'] as String)
          : null,
      user: json['user'] != null ? User.fromJson(json['user']) : null,
    );
  }

  /// 将 Post 对象转换为 JSON
  /// 返回:
  ///   - Map<String, dynamic>: JSON 映射对象
  Map<String, dynamic> toJson() => {
        'id': id,
        'user_id': userId,
        'title': title,
        'content': content,
        'status': status,
        'like_count': likeCount,
        'view_count': viewCount,
        'created_at': createdAt?.toIso8601String(),
        'updated_at': updatedAt?.toIso8601String(),
        if (user != null) 'user': user!.toJson(),
      };

  /// 复制 Post 对象并修改指定字段
  /// 参数:
  ///   - id: 新的 ID（可选）
  ///   - title: 新的标题（可选）
  ///   - 等其他字段...
  /// 返回:
  ///   - Post: 新的 Post 对象
  Post copyWith({
    String? id,
    String? userId,
    String? title,
    String? content,
    String? status,
    int? likeCount,
    int? viewCount,
    DateTime? createdAt,
    DateTime? updatedAt,
    User? user,
  }) =>
      Post(
        id: id ?? this.id,
        userId: userId ?? this.userId,
        title: title ?? this.title,
        content: content ?? this.content,
        status: status ?? this.status,
        likeCount: likeCount ?? this.likeCount,
        viewCount: viewCount ?? this.viewCount,
        createdAt: createdAt ?? this.createdAt,
        updatedAt: updatedAt ?? this.updatedAt,
        user: user ?? this.user,
      );
}

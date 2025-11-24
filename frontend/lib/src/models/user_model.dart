/// 用户模型
/// 表示应用程序中的用户
class User {
  /// 用户唯一标识
  final String id;

  /// 用户名
  final String username;

  /// 邮箱地址
  final String email;

  /// 用户昵称
  final String? nickname;

  /// 用户头像 URL
  final String? avatar;

  /// 用户简介
  final String? bio;

  /// 账户是否已激活
  final bool isActive;

  /// 账户创建时间
  final DateTime? createdAt;

  /// 账户最后更新时间
  final DateTime? updatedAt;

  /// 构造函数
  User({
    required this.id,
    required this.username,
    required this.email,
    this.nickname,
    this.avatar,
    this.bio,
    this.isActive = true,
    this.createdAt,
    this.updatedAt,
  });

  /// 从 JSON 创建 User 对象
  /// 参数:
  ///   - json: JSON 映射对象
  /// 返回:
  ///   - User: 新创建的 User 对象
  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'] as String? ?? '',
      username: json['username'] as String? ?? '',
      email: json['email'] as String? ?? '',
      nickname: json['nickname'] as String?,
      avatar: json['avatar'] as String?,
      bio: json['bio'] as String?,
      isActive: json['is_active'] as bool? ?? true,
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at'] as String)
          : null,
      updatedAt: json['updated_at'] != null
          ? DateTime.tryParse(json['updated_at'] as String)
          : null,
    );
  }

  /// 将 User 对象转换为 JSON
  /// 返回:
  ///   - Map<String, dynamic>: JSON 映射对象
  Map<String, dynamic> toJson() => {
        'id': id,
        'username': username,
        'email': email,
        'nickname': nickname,
        'avatar': avatar,
        'bio': bio,
        'is_active': isActive,
        'created_at': createdAt?.toIso8601String(),
        'updated_at': updatedAt?.toIso8601String(),
      };

  /// 复制 User 对象并修改指定字段
  /// 参数:
  ///   - id: 新的 ID（可选）
  ///   - username: 新的用户名（可选）
  ///   - 等其他字段...
  /// 返回:
  ///   - User: 新的 User 对象
  User copyWith({
    String? id,
    String? username,
    String? email,
    String? nickname,
    String? avatar,
    String? bio,
    bool? isActive,
    DateTime? createdAt,
    DateTime? updatedAt,
  }) =>
      User(
        id: id ?? this.id,
        username: username ?? this.username,
        email: email ?? this.email,
        nickname: nickname ?? this.nickname,
        avatar: avatar ?? this.avatar,
        bio: bio ?? this.bio,
        isActive: isActive ?? this.isActive,
        createdAt: createdAt ?? this.createdAt,
        updatedAt: updatedAt ?? this.updatedAt,
      );
}

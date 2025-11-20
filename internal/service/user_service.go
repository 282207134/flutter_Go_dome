package service

import (
    "errors"
    "gin-study-project/internal/model"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

// UserService 用户服务结构体
type UserService struct {
    users  []model.User          // 用户存储（实际项目中应使用数据库）
    nextID uint                  // 下一个用户ID
}

// NewUserService 创建用户服务实例
func NewUserService() *UserService {
    // 初始化一些测试数据
    users := []model.User{
        {
            ID:        1,
            Username:  "admin",
            Email:     "admin@example.com",
            Password:  hashPassword("admin123"),
            FirstName: "管理员",
            LastName:  "系统",
            Age:       30,
            Role:      "admin",
            Status:    "active",
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
        },
        {
            ID:        2,
            Username:  "user",
            Email:     "user@example.com",
            Password:  hashPassword("user123"),
            FirstName: "测试",
            LastName:  "用户",
            Age:       25,
            Role:      "user",
            Status:    "active",
            CreatedAt: time.Now(),
            UpdatedAt: time.Now(),
        },
    }
    
    return &UserService{
        users:  users,
        nextID: uint(len(users) + 1),
    }
}

// Register 用户注册
func (s *UserService) Register(req *model.UserRegister) (*model.User, error) {
    // 检查用户名是否已存在
    if s.findByUsername(req.Username) != nil {
        return nil, errors.New("用户名已存在")
    }
    
    // 检查邮箱是否已存在
    if s.findByEmail(req.Email) != nil {
        return nil, errors.New("邮箱已存在")
    }
    
    // 创建新用户
    user := model.User{
        ID:        s.nextID,
        Username:  req.Username,
        Email:     req.Email,
        Password:  hashPassword(req.Password),
        FirstName: req.FirstName,
        LastName:  req.LastName,
        Age:       req.Age,
        Role:      "user",
        Status:    "active",
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    
    // 添加到存储
    s.users = append(s.users, user)
    s.nextID++
    
    // 清除密码字段
    user.Password = ""
    
    return &user, nil
}

// Login 用户登录
func (s *UserService) Login(req *model.UserLogin) (string, *model.User, error) {
    // 查找用户（支持用户名或邮箱登录）
    var user *model.User
    if u := s.findByUsername(req.Username); u != nil {
        user = u
    } else if u := s.findByEmail(req.Username); u != nil {
        user = u
    } else {
        return "", nil, errors.New("用户不存在")
    }
    
    // 检查用户状态
    if !user.IsActive() {
        return "", nil, errors.New("用户账户已被禁用")
    }
    
    // 验证密码
    if !checkPassword(req.Password, user.Password) {
        return "", nil, errors.New("密码错误")
    }
    
    // 生成JWT令牌
    token, err := s.generateToken(user)
    if err != nil {
        return "", nil, err
    }
    
    // 清除密码字段
    user.Password = ""
    
    return token, user, nil
}

// GetUsers 获取用户列表（分页）
func (s *UserService) GetUsers(page, size int) ([]model.User, int64, error) {
    // 简单的分页实现
    total := int64(len(s.users))
    
    // 计算偏移量
    offset := (page - 1) * size
    
    // 检查边界
    if offset >= len(s.users) {
        return []model.User{}, total, nil
    }
    
    // 计算结束位置
    end := offset + size
    if end > len(s.users) {
        end = len(s.users)
    }
    
    // 获取分页数据
    users := s.users[offset:end]
    
    // 清除密码字段
    for i := range users {
        users[i].Password = ""
    }
    
    return users, total, nil
}

// GetAllUsers 获取所有用户（管理员用）
func (s *UserService) GetAllUsers() ([]model.User, error) {
    users := make([]model.User, len(s.users))
    copy(users, s.users)
    
    // 清除密码字段
    for i := range users {
        users[i].Password = ""
    }
    
    return users, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
    for _, user := range s.users {
        if user.ID == id {
            // 清除密码字段
            user.Password = ""
            return &user, nil
        }
    }
    return nil, errors.New("用户不存在")
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(id uint, req *model.UserUpdate) (*model.User, error) {
    user := s.findByID(id)
    if user == nil {
        return nil, errors.New("用户不存在")
    }
    
    // 更新字段（只更新非空字段）
    if req.FirstName != nil {
        user.FirstName = *req.FirstName
    }
    if req.LastName != nil {
        user.LastName = *req.LastName
    }
    if req.Age != nil {
        user.Age = *req.Age
    }
    if req.Avatar != nil {
        user.Avatar = *req.Avatar
    }
    
    user.UpdatedAt = time.Now()
    
    // 清除密码字段
    user.Password = ""
    
    return user, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
    for i, user := range s.users {
        if user.ID == id {
            // 从切片中删除用户
            s.users = append(s.users[:i], s.users[i+1:]...)
            return nil
        }
    }
    return errors.New("用户不存在")
}

// CreateUser 管理员创建用户
func (s *UserService) CreateUser(req *model.UserCreate) (*model.User, error) {
    // 检查用户名是否已存在
    if s.findByUsername(req.Username) != nil {
        return nil, errors.New("用户名已存在")
    }
    
    // 检查邮箱是否已存在
    if s.findByEmail(req.Email) != nil {
        return nil, errors.New("邮箱已存在")
    }
    
    // 创建新用户
    user := model.User{
        ID:        s.nextID,
        Username:  req.Username,
        Email:     req.Email,
        Password:  hashPassword(req.Password),
        FirstName: req.FirstName,
        LastName:  req.LastName,
        Age:       req.Age,
        Role:      req.Role,
        Status:    req.Status,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    
    // 添加到存储
    s.users = append(s.users, user)
    s.nextID++
    
    // 清除密码字段
    user.Password = ""
    
    return &user, nil
}

// findByUsername 根据用户名查找用户
func (s *UserService) findByUsername(username string) *model.User {
    for i := range s.users {
        if s.users[i].Username == username {
            return &s.users[i]
        }
    }
    return nil
}

// findByEmail 根据邮箱查找用户
func (s *UserService) findByEmail(email string) *model.User {
    for i := range s.users {
        if s.users[i].Email == email {
            return &s.users[i]
        }
    }
    return nil
}

// findByID 根据ID查找用户
func (s *UserService) findByID(id uint) *model.User {
    for i := range s.users {
        if s.users[i].ID == id {
            return &s.users[i]
        }
    }
    return nil
}

// generateToken 生成JWT令牌
func (s *UserService) generateToken(user *model.User) (string, error) {
    // 创建JWT声明
    claims := jwt.MapClaims{
        "user_id":  user.ID,
        "username": user.Username,
        "role":     user.Role,
        "exp":      time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
        "iat":      time.Now().Unix(),
    }
    
    // 创建令牌
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    
    // 签名令牌（实际项目中应从配置中获取密钥）
    tokenString, err := token.SignedString([]byte("your-secret-key"))
    if err != nil {
        return "", err
    }
    
    return tokenString, nil
}

// hashPassword 密码哈希
func hashPassword(password string) string {
    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(hash)
}

// checkPassword 验证密码
func checkPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
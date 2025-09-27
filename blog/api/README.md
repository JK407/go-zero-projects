# 博客用户服务API

## 📖 项目简介

这是一个企业级博客系统的用户管理服务API，基于Go-Zero框架设计，提供完整的用户认证、信息管理、关系管理和权限控制功能。

## 🚀 功能特性

### 核心功能
- ✅ 用户注册/登录/登出
- ✅ JWT双令牌认证机制
- ✅ 用户信息管理
- ✅ 头像上传
- ✅ 密码修改
- ✅ 用户关注/粉丝系统
- ✅ 个性化设置管理
- ✅ 验证码防护
- ✅ 管理员后台管理

### 企业级特性
- 🔐 多层级权限控制
- 🛡️ 安全防护机制
- 📊 操作审计日志
- 🔄 标准化响应格式
- 📱 RESTful API设计
- 🎯 链路追踪支持

## 🏗️ 架构设计

### API版本
- **当前版本**: v1.0.0
- **API前缀**: `/api/v1`

### 权限层级
1. **公开接口**: 无需认证
2. **用户接口**: 需要JWT认证
3. **管理员接口**: 需要JWT认证 + 管理员权限

### 响应格式
```json
{
  "code": 200,
  "message": "success",
  "traceId": "trace-id-123",
  "data": {}
}
```

## 📋 API接口文档

### 认证模块 (`/api/v1/auth`)

| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| POST | `/auth/register` | 用户注册 | ❌ |
| POST | `/auth/login` | 用户登录 | ❌ |
| POST | `/auth/refresh` | 刷新令牌 | ❌ |
| POST | `/auth/logout` | 用户登出 | ✅ |
| GET | `/auth/captcha` | 获取验证码 | ❌ |

### 用户模块 (`/api/v1/user`)

| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| GET | `/user/profile` | 获取当前用户信息 | ✅ |
| GET | `/user/info/:userId` | 获取指定用户信息 | ✅ |
| PUT | `/user/profile` | 更新用户信息 | ✅ |
| PUT | `/user/password` | 修改密码 | ✅ |
| POST | `/user/avatar` | 上传头像 | ✅ |
| POST | `/user/follow` | 关注用户 | ✅ |
| DELETE | `/user/follow` | 取消关注 | ✅ |
| GET | `/user/:userId/following` | 获取关注列表 | ✅ |
| GET | `/user/:userId/followers` | 获取粉丝列表 | ✅ |
| GET | `/user/settings` | 获取用户设置 | ✅ |
| PUT | `/user/settings` | 更新用户设置 | ✅ |

### 管理员模块 (`/api/v1/admin`)

| 方法 | 路径 | 描述 | 认证 |
|------|------|------|------|
| GET | `/admin/users` | 获取用户列表 | 🔑 |
| PUT | `/admin/user/status` | 更新用户状态 | 🔑 |
| PUT | `/admin/user/role` | 更新用户角色 | 🔑 |

> 🔑 表示需要管理员权限

## 🔧 技术栈

- **框架**: Go-Zero
- **认证**: JWT (Access Token + Refresh Token)
- **数据验证**: 内置验证器
- **API文档**: Go-Zero API语法
- **中间件**: JWT认证、管理员权限验证

## 📦 项目结构

```
blog/
├── api/
│   └── user.api          # API定义文件
├── rpc/                  # RPC服务目录
└── README.md            # 项目文档
```

## 🚀 快速开始

### 1. 环境要求
- Go 1.19+
- Go-Zero CLI工具

### 2. 安装Go-Zero CLI
```bash
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

### 3. 生成代码
```bash
# 生成HTTP服务代码
goctl api go -api blog/api/user.api -dir ./

# 生成API文档
goctl api doc -api blog/api/user.api -dir ./docs
```

### 4. 运行服务
```bash
go mod tidy
go run main.go
```

## 🔐 认证机制

### JWT双令牌设计
- **Access Token**: 短期有效（15分钟），用于API访问
- **Refresh Token**: 长期有效（7天），用于刷新Access Token

### 令牌使用流程
1. 用户登录获取双令牌
2. 使用Access Token访问API
3. Access Token过期时使用Refresh Token刷新
4. 登出时清除所有令牌

## 👥 用户角色权限

### 角色类型
- **user**: 普通用户
- **editor**: 编辑用户
- **admin**: 管理员

### 权限矩阵
| 功能 | user | editor | admin |
|------|------|--------|-------|
| 基础用户功能 | ✅ | ✅ | ✅ |
| 内容编辑 | ❌ | ✅ | ✅ |
| 用户管理 | ❌ | ❌ | ✅ |
| 系统设置 | ❌ | ❌ | ✅ |

## 📊 数据模型

### 用户信息字段
```json
{
  "userId": 123,
  "username": "用户名",
  "nickname": "昵称",
  "email": "邮箱",
  "avatar": "头像URL",
  "bio": "个人简介",
  "gender": 1,
  "birthday": "1990-01-01",
  "location": "所在地",
  "website": "个人网站",
  "status": 1,
  "role": "user",
  "level": 1,
  "points": 100,
  "followCount": 10,
  "fansCount": 5,
  "postCount": 20,
  "createdAt": "2023-01-01T00:00:00Z",
  "updatedAt": "2023-01-01T00:00:00Z",
  "lastLoginAt": "2023-01-01T00:00:00Z"
}
```

## 🛡️ 安全特性

### 输入验证
- 用户名：3-20字符
- 密码：8-32字符，包含字母数字
- 邮箱：标准邮箱格式验证
- 昵称：最大50字符
- 个人简介：最大200字符

### 安全防护
- 验证码防暴力破解
- JWT令牌过期机制
- 密码加密存储
- 操作日志记录
- 双因子认证支持

## 📈 监控与日志

### 链路追踪
每个API请求都会生成唯一的TraceId，便于问题排查和性能监控。

### 操作审计
管理员操作会记录详细的审计日志，包括：
- 操作时间
- 操作用户
- 操作类型
- 操作对象
- 操作原因

## 🔄 版本更新

### v1.0.0 (当前版本)
- ✅ 完整的用户认证体系
- ✅ 用户信息管理功能
- ✅ 关注/粉丝系统
- ✅ 管理员后台功能
- ✅ 安全防护机制

### 后续规划
- 🔄 OAuth第三方登录
- 🔄 短信验证码
- 🔄 用户标签系统
- 🔄 积分等级体系
- 🔄 消息通知系统

## 🤝 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 📞 联系方式

- 项目维护者：开发团队
- 邮箱：dev@example.com
- 项目地址：https://github.com/your-org/blog-user-service

## 🙏 致谢

感谢以下开源项目：
- [Go-Zero](https://github.com/zeromicro/go-zero) - 微服务框架
- [JWT-Go](https://github.com/golang-jwt/jwt) - JWT实现
- [Validator](https://github.com/go-playground/validator) - 数据验证

---

**注意**: 这是一个API设计文档，实际使用时需要根据具体业务需求进行调整和完善。
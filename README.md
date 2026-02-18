# 打牌记账小程序 - 后端项目

完整的 Go 后端服务，提供微信小程序所需的所有 API 接口。

## 项目结构

```
oneone-xhy-backend/
├── config/              # 配置管理
│   └── config.go
├── database/            # 数据库连接
│   └── db.go
├── handlers/            # API 处理器
│   ├── auth.go         # 认证接口
│   ├── room.go         # 房间接口
│   ├── transaction.go  # 转账接口
│   ├── settlement.go   # 结算接口
│   └── history.go      # 历史记录接口
├── middleware/          # 中间件
│   ├── auth.go         # JWT 鉴权
│   └── cors.go         # CORS 跨域
├── models/              # 数据模型
│   ├── user.go
│   ├── room.go
│   ├── room_member.go
│   ├── transaction.go
│   └── settlement.go
├── tasks/               # 定时任务
│   └── auto_dissolve.go
├── utils/               # 工具函数
│   ├── jwt.go          # JWT 生成/解析
│   ├── id.go           # ID 生成
│   └── wechat.go       # 微信 API
├── .env                 # 环境变量
├── .env.example         # 环境变量示例
├── go.mod               # Go 依赖
├── go.sum
└── main.go              # 主入口
```

## 快速开始

### 1. 安装依赖

```bash
go mod download
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```env
SERVER_PORT=8080
GIN_MODE=debug

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=oneone

JWT_SECRET=your_jwt_secret_key_change_this_in_production

WECHAT_APP_ID=your_wechat_app_id
WECHAT_APP_SECRET=your_wechat_app_secret
```

### 3. 创建数据库

```bash
createdb oneone
```

或使用 PostgreSQL 客户端：

```sql
CREATE DATABASE oneone;
```

### 4. 运行项目

```bash
go run main.go
```

或编译后运行：

```bash
go build -o oneone-backend
./oneone-backend
```

服务将在 `http://localhost:8080` 启动。

## API 接口

### 认证接口

- `POST /api/auth/login` - 微信登录
- `PUT /api/auth/nickname` - 更新昵称

### 房间接口

- `POST /api/rooms` - 创建房间
- `POST /api/rooms/join` - 加入房间
- `GET /api/rooms/:id` - 获取房间信息（轮询）
- `POST /api/rooms/:id/exit` - 退出房间

### 转账接口

- `POST /api/transactions` - 发起转账
- `GET /api/transactions` - 获取流水记录

### 结算接口

- `GET /api/settlements/:roomId` - 查看结算
- `POST /api/settlements/:roomId` - 最终结算

### 历史记录接口

- `GET /api/history/rooms` - 历史房间列表
- `GET /api/history/rooms/:id/transactions` - 历史流水详情

### 健康检查

- `GET /health` - 服务健康检查

## 功能特性

### 核心功能

- ✅ 微信登录（code2session）
- ✅ JWT 鉴权
- ✅ 房间管理（创建、加入、退出）
- ✅ 转账功能（事务处理）
- ✅ 实时余额更新
- ✅ 结算功能
- ✅ 历史记录查询

### 技术特性

- ✅ GORM 数据库 ORM
- ✅ PostgreSQL 数据库
- ✅ JWT 认证
- ✅ CORS 跨域支持
- ✅ 事务处理
- ✅ 定时任务（自动解散 24 小时未活跃房间）
- ✅ 统一错误响应格式

## 数据库表结构

### users - 用户表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | varchar(32) | 用户 ID |
| open_id | varchar(64) | 微信 OpenID |
| nickname | varchar(50) | 昵称 |
| avatar_url | varchar(255) | 头像 URL |
| total_score | decimal(10,2) | 总分 |
| win_rate | decimal(5,2) | 胜率 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |

### rooms - 房间表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | varchar(32) | 房间 ID |
| room_code | varchar(20) | 房间号 |
| creator_id | varchar(32) | 创建者 ID |
| status | smallint | 状态（1=进行中，2=已结束） |
| created_at | timestamp | 创建时间 |
| last_active_at | timestamp | 最后活跃时间 |
| ended_at | timestamp | 结束时间 |

### room_members - 房间成员表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | varchar(32) | 成员 ID |
| room_id | varchar(32) | 房间 ID |
| user_id | varchar(32) | 用户 ID |
| nickname | varchar(50) | 昵称 |
| avatar_url | varchar(255) | 头像 URL |
| balance | decimal(10,2) | 余额 |
| joined_at | timestamp | 加入时间 |

### transactions - 交易表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | varchar(32) | 交易 ID |
| room_id | varchar(32) | 房间 ID |
| payer_id | varchar(32) | 付款人 ID |
| payer_name | varchar(50) | 付款人昵称 |
| payer_avatar | varchar(255) | 付款人头像 |
| payee_id | varchar(32) | 收款人 ID |
| payee_name | varchar(50) | 收款人昵称 |
| payee_avatar | varchar(255) | 收款人头像 |
| amount | decimal(10,2) | 金额 |
| created_at | timestamp | 创建时间 |

### settlements - 结算表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | varchar(32) | 结算 ID |
| room_id | varchar(32) | 房间 ID |
| result | jsonb | 结算结果 |
| settled_at | timestamp | 结算时间 |

## 定时任务

### 自动解散任务

- 每 30 分钟执行一次
- 自动解散 24 小时未活跃的房间
- 自动生成结算记录

## 开发说明

### 添加新接口

1. 在 `handlers/` 目录创建处理器函数
2. 在 `main.go` 中注册路由
3. 如需鉴权，使用 `middleware.AuthMiddleware()`

### 添加新模型

1. 在 `models/` 目录创建模型文件
2. 在 `database/db.go` 的 `autoMigrate()` 中添加模型

### 错误码说明

| 错误码 | 说明 |
|-------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 未登录 |
| 1003 | Token 无效 |
| 2001 | 房间不存在 |
| 2002 | 房间已满 |
| 2003 | 房间已结束 |
| 2004 | 用户不在房间内 |
| 3001 | 余额不足 |
| 3002 | 金额无效 |
| 9999 | 服务器错误 |

## 部署

### Docker 部署（推荐）

```bash
# 构建镜像
docker build -t oneone-backend .

# 运行容器
docker run -d \
  -p 8080:8080 \
  --env-file .env \
  --name oneone-backend \
  oneone-backend
```

### 直接部署

```bash
# 编译
go build -o oneone-backend

# 运行
./oneone-backend
```

## 许可证

MIT

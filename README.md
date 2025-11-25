# Gin Web 项目

一个标准的 Golang Gin Web 项目，采用分层架构设计。

## 项目结构

```
mcap-web/
├── main.go           # 程序入口
├── config/           # 配置管理
│   └── config.go
├── router/           # 路由定义
│   └── router.go
├── handler/          # 处理器层（控制器）
│   ├── user.go
│   └── health.go
├── service/          # 业务逻辑层
│   └── user_service.go
├── model/            # 数据模型
│   └── user.go
├── go.mod
└── README.md
```

## 架构说明

- **main.go**: 应用程序入口，负责初始化配置和路由
- **config/**: 配置管理，存放应用配置信息
- **router/**: 路由层，定义所有 API 路由
- **handler/**: 处理器层，处理 HTTP 请求和响应
- **service/**: 业务逻辑层，实现具体的业务逻辑
- **model/**: 数据模型，定义数据结构

## 安装依赖

```bash
go mod tidy
```

## 运行项目

```bash
go run main.go
```

服务器将在 http://localhost:8080 启动

## API 接口

### 健康检查
```bash
curl http://localhost:8080/api/health
```

### 用户管理

#### 获取所有用户
```bash
curl http://localhost:8080/api/user
```

#### 获取指定用户
```bash
curl http://localhost:8080/api/user/1
```

#### 创建用户
```bash
curl -X POST http://localhost:8080/api/user \
  -H "Content-Type: application/json" \
  -d '{"name":"王五","email":"wangwu@example.com","age":28}'
```

#### 更新用户
```bash
curl -X PUT http://localhost:8080/api/user/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","email":"zhangsan@example.com","age":26}'
```

#### 删除用户
```bash
curl -X DELETE http://localhost:8080/api/user/1
```

## 响应格式

成功响应：
```json
{
  "code": 0,
  "msg": "success",
  "data": {...}
}
```

错误响应：
```json
{
  "code": -1,
  "msg": "error message"
}
```

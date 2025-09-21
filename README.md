# 分布式游戏活动节点 (Activity Node)

一个高性能、可动态伸缩的分布式游戏活动管理系统，专门为大型多人在线游戏提供活动配置、管理和执行服务。

## 🚀 特性

- **高性能架构**: 基于Go语言构建，支持高并发处理
- **分布式设计**: 微服务架构，支持水平扩展
- **动态配置**: 支持活动的动态创建、修改和发布
- **实时监控**: 集成Prometheus + Grafana监控体系
- **缓存优化**: Redis缓存提升响应速度
- **数据持久化**: MongoDB存储，支持复杂查询
- **服务发现**: Consul配置中心和服务注册
- **消息队列**: NATS实现异步处理
- **容器化部署**: Docker + Docker Compose一键部署

## 🏗️ 技术架构

### 技术栈
- **后端**: Go 1.21 + Gin + gRPC
- **数据库**: MongoDB 7.0 + Redis 7.0
- **消息队列**: NATS 2.10
- **配置中心**: Consul 1.16
- **监控**: Prometheus + Grafana
- **负载均衡**: Nginx 1.24
- **容器化**: Docker + Docker Compose

### 系统架构图

```
┌─────────────────┐    ┌─────────────────┐
│   游戏客户端    │    │   管理后台      │
└─────────┬───────┘    └─────────┬───────┘
          │                      │
          └──────────┬───────────┘
                     │
            ┌────────▼────────┐
            │  Nginx (LB)     │
            └────────┬────────┘
                     │
            ┌────────▼────────┐
            │  API Gateway    │
            └────────┬────────┘
                     │
    ┌────────────────┼────────────────┐
    │                │                │
┌───▼───┐    ┌──────▼──────┐    ┌───▼───┐
│活动服务│    │   用户服务   │    │统计服务│
└───┬───┘    └──────┬──────┘    └───┬───┘
    │               │               │
    └───────────────┼───────────────┘
                    │
    ┌───────────────┼───────────────┐
    │               │               │
┌───▼───┐    ┌─────▼─────┐    ┌───▼───┐
│MongoDB│    │   Redis   │    │ NATS  │
└───────┘    └───────────┘    └───────┘
```

## 📦 项目结构

```
activity-node/
├── cmd/                    # 应用入口
│   └── main.go
├── internal/               # 内部包
│   ├── config/            # 配置管理
│   ├── database/          # 数据库连接
│   ├── handler/           # HTTP处理器
│   ├── middleware/        # 中间件
│   ├── models/            # 数据模型
│   ├── repository/        # 数据仓储层
│   ├── router/            # 路由配置
│   ├── server/            # 服务器
│   └── service/           # 业务服务层
├── scripts/               # 脚本文件
├── monitoring/            # 监控配置
├── nginx/                 # Nginx配置
├── .env.example          # 环境变量示例
├── docker-compose.yml    # Docker编排
├── Dockerfile           # Docker镜像
├── go.mod              # Go模块
└── README.md           # 项目文档
```

## 🚀 快速开始

### 环境要求

- Go 1.21+
- Docker 20.0+
- Docker Compose 2.0+

### 本地开发

1. **克隆项目**
```bash
git clone <repository-url>
cd activity-node
```

2. **安装依赖**
```bash
go mod download
```

3. **配置环境变量**
```bash
cp .env.example .env
# 编辑 .env 文件，配置数据库连接等信息
```

4. **启动依赖服务**
```bash
# 启动MongoDB、Redis等依赖服务
docker-compose up -d mongodb redis consul nats
```

5. **运行应用**
```bash
go run cmd/main.go
```

### Docker部署

1. **一键启动所有服务**
```bash
docker-compose up -d
```

2. **查看服务状态**
```bash
docker-compose ps
```

3. **查看日志**
```bash
docker-compose logs -f activity-node
```

## 🔧 配置说明

### 环境变量

| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| SERVER_PORT | 服务端口 | :8080 |
| MONGODB_URI | MongoDB连接地址 | mongodb://localhost:27017 |
| REDIS_ADDR | Redis地址 | localhost:6379 |
| JWT_SECRET | JWT密钥 | your-jwt-secret-key |
| LOG_LEVEL | 日志级别 | info |

### 服务端口

| 服务 | 端口 | 描述 |
|------|------|------|
| Activity Node | 8080 | 主服务API |
| MongoDB | 27017 | 数据库 |
| Redis | 6379 | 缓存 |
| Consul | 8500 | 配置中心 |
| NATS | 4222 | 消息队列 |
| Prometheus | 9091 | 监控数据 |
| Grafana | 3000 | 监控面板 |
| Nginx | 80/443 | 负载均衡 |

## 📚 API文档

### 认证接口

```http
POST /api/v1/auth/login
POST /api/v1/auth/register
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
```

### 活动接口

```http
GET    /api/v1/activities          # 获取活动列表
GET    /api/v1/activities/active   # 获取活跃活动
GET    /api/v1/activities/:id      # 获取活动详情
POST   /api/v1/activities/:id/join # 参与活动
GET    /api/v1/activities/:id/progress # 获取进度
PUT    /api/v1/activities/:id/progress # 更新进度
```

### 管理接口

```http
POST   /api/v1/admin/activities     # 创建活动
PUT    /api/v1/admin/activities/:id # 更新活动
DELETE /api/v1/admin/activities/:id # 删除活动
POST   /api/v1/admin/activities/:id/publish # 发布活动
```

## 🔍 监控和日志

### Prometheus指标

访问 `http://localhost:9091` 查看Prometheus监控数据

### Grafana面板

访问 `http://localhost:3000` 查看Grafana监控面板
- 用户名: admin
- 密码: admin123

### 健康检查

```bash
curl http://localhost:8080/health
```

## 🧪 测试

### 运行测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./internal/service

# 运行测试并显示覆盖率
go test -cover ./...
```

### API测试

使用提供的Postman集合或curl命令测试API：

```bash
# 健康检查
curl http://localhost:8080/health

# 获取活跃活动
curl http://localhost:8080/api/v1/activities/active

# 用户注册
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'
```

## 🚀 部署

### 生产环境部署

1. **修改配置**
```bash
# 修改生产环境配置
cp .env.example .env.production
# 编辑生产环境配置
```

2. **构建镜像**
```bash
docker build -t activity-node:latest .
```

3. **部署到Kubernetes**
```bash
# 使用提供的k8s配置文件
kubectl apply -f k8s/
```

### 性能优化

- **数据库优化**: 合理设置MongoDB索引
- **缓存策略**: 配置Redis缓存过期时间
- **连接池**: 调整数据库连接池大小
- **负载均衡**: 配置Nginx负载均衡策略

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 📞 支持

如果您有任何问题或建议，请：

- 提交 [Issue](https://github.com/your-repo/activity-node/issues)
- 发送邮件至 support@example.com
- 查看 [Wiki](https://github.com/your-repo/activity-node/wiki) 文档

## 🎯 路线图

- [ ] 支持更多活动类型
- [ ] 实现活动模板系统
- [ ] 添加A/B测试功能
- [ ] 支持多语言国际化
- [ ] 实现实时推送通知
- [ ] 添加数据分析报表
- [ ] 支持插件扩展机制

---

**Activity Node** - 让游戏活动管理更简单、更高效！ 🎮
# MindMosaic 博客系统 - 后端

MindMosaic 博客系统的 Go 后端，基于 Gin 框架开发，提供 RESTful API 接口。

## 技术栈

- **语言**: Go 1.18+
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: MySQL
- **搜索引擎**: Meilisearch
- **日志**: Zap
- **认证**: JWT
- **部署**: Docker & Kubernetes

## 架构设计

```
go-backend/
├── cmd/                # 程序入口
├── internal/           # 内部包
│   ├── config/         # 配置管理
│   ├── db/             # 数据库连接
│   ├── middleware/     # 中间件
│   ├── model/          # 数据模型
│   ├── repository/     # 数据访问层
│   ├── service/        # 业务逻辑层
│   ├── controller/     # 控制器
│   ├── router/         # 路由定义
│   └── search/         # 搜索引擎
├── pkg/                # 公共包
│   └── logger/         # 日志工具
└── Dockerfile          # Docker构建文件
```

## 技术路线

### 阶段一：基础功能
- [x] 基础项目搭建
- [ ] 文章CRUD
- [ ] 分类标签管理
- [ ] JWT认证授权
- [ ] Meilisearch集成

### 阶段二：缓存实现
- [ ] 内存缓存集成
- [ ] Redis缓存集成
- [ ] 多级缓存策略
- [ ] 缓存预热与失效

### 阶段三：消息队列
- [ ] NATS集成
- [ ] 异步搜索索引更新
- [ ] 异步任务处理
- [ ] 消息持久化

## 开发指南

### 环境要求
- Go 1.18+
- Docker
- MySQL 8.0+
- Meilisearch

### 本地开发

1. 安装依赖
```bash
go mod download
```

2. 创建环境配置
```bash
cp .env.example .env
# 编辑 .env 文件设置环境变量
```

3. 运行服务
```bash
go run cmd/main.go
```

### API文档
启动服务后，访问 `http://localhost:8080/swagger/index.html` 查看API文档。

## 部署
本项目使用Docker容器化部署，Kubernetes编排。详见根目录下的manifests文件夹。
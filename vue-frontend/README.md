# MindMosaic 博客系统 - 前端

MindMosaic 博客系统的 Vue 前端，提供现代化、响应式的用户界面。

## 技术栈

- **框架**: Vue 3
- **状态管理**: Vuex/Pinia
- **路由**: Vue Router
- **UI组件**: Element Plus
- **HTTP客户端**: Axios
- **构建工具**: Vite
- **部署**: Docker & Kubernetes

## 架构设计

```
vue-frontend/
├── public/           # 静态资源
├── src/              # 源代码
│   ├── assets/       # 资源文件
│   ├── components/   # 公共组件
│   ├── layouts/      # 布局组件
│   ├── router/       # 路由配置
│   ├── services/     # API服务
│   ├── store/        # 状态管理
│   ├── utils/        # 工具函数
│   ├── views/        # 页面视图
│   ├── App.vue       # 应用入口
│   └── main.js       # 主入口文件
├── Dockerfile        # Docker构建文件
└── vue.config.js     # Vue配置文件
```

## 功能路线

### 阶段一：基础功能
- [x] 项目初始化
- [ ] 博客首页
- [ ] 文章阅读页
- [ ] 分类与标签页
- [ ] 归档页
- [ ] 管理员登录界面

### 阶段二：进阶功能
- [ ] 文章编辑器
- [ ] Markdown支持
- [ ] 代码高亮
- [ ] 文章管理
- [ ] 媒体管理

### 阶段三：用户体验优化
- [ ] 响应式设计
- [ ] 深色模式
- [ ] 自定义主题
- [ ] 阅读进度
- [ ] 文章目录

### 阶段四：性能优化
- [ ] 前端缓存
- [ ] 懒加载
- [ ] 服务端渲染
- [ ] PWA支持
- [ ] 预渲染

## 开发指南

### 环境要求
- Node.js 16+
- npm 8+ 或 yarn 1.22+

### 本地开发

1. 安装依赖
```bash
npm install
# 或
yarn install
```

2. 启动开发服务器
```bash
npm run serve
# 或
yarn serve
```

3. 构建生产版本
```bash
npm run build
# 或
yarn build
```

### 项目结构说明

- **components/**: 可重用的Vue组件
- **views/**: 页面级组件，由路由直接加载
- **services/**: API调用和数据处理
- **store/**: 全局状态管理

## 部署
本项目使用Docker容器化部署，Kubernetes编排。详见根目录下的manifests文件夹。
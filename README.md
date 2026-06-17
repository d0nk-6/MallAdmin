# MallAdmin — 电商后台管理系统

全栈电商后台管理系统，基于 **React + TypeScript + Ant Design** (前端) 和 **Go + Gin + GORM** (后端)。

## 功能模块

- **登录认证** — JWT 双 Token 机制 (access 2h / refresh 7d)、401 自动刷新
- **数据看板** — 销售额/订单/用户/商品统计卡片 + 近7日趋势图 (ECharts)
- **商品管理** — 商品 CRUD、分类管理、上下架、搜索筛选
- **订单管理** — 订单列表、状态流转 (待支付→已支付→已发货→已完成)、详情抽屉
- **用户管理** — 用户 CRUD、启用/禁用、角色分配
- **RBAC 权限** — 角色 CRUD + 菜单/按钮权限配置

## 技术栈

| 层 | 技术 |
|---|------|
| 前端框架 | React 18 + TypeScript + Vite |
| UI | Ant Design 6 |
| 状态管理 | Zustand |
| 路由 | React Router v7 |
| HTTP | Axios (拦截器 + Token 刷新队列) |
| 图表 | ECharts |
| 后端 | Go + Gin + GORM |
| 数据库 | SQLite (纯 Go 驱动，零依赖) |
| 认证 | JWT (golang-jwt/v5) |

## 目录结构

```
MallAdmin/
├── README.md
├── .gitignore
├── mall-admin-web/          # 前端项目
│   ├── src/
│   │   ├── api/             # API 请求模块
│   │   ├── layouts/         # 布局组件
│   │   ├── pages/           # 页面 (login/dashboard/products/orders/users/roles)
│   │   ├── router/          # 路由配置 + 守卫
│   │   ├── store/           # Zustand 状态管理
│   │   └── utils/           # 工具函数 (request 封装 / token 管理)
│   ├── .prettierrc          # Prettier 配置
│   └── vite.config.ts       # Vite 配置 + API 代理
│
└── mall-admin-server/       # 后端项目
    ├── cmd/main.go          # 入口 + 种子数据
    ├── config/              # 环境配置
    ├── internal/
    │   ├── handler/         # HTTP 处理层
    │   ├── middleware/      # JWT / CORS / Logger
    │   ├── model/           # 数据模型
    │   ├── repository/      # 数据访问层
    │   ├── service/         # 业务逻辑层
    │   └── router/          # 路由注册
    └── pkg/                 # 公共包 (jwt / response)
```

## 快速开始

### 环境要求
- Node.js >= 18
- Go >= 1.21

### 1. 启动后端

```bash
cd mall-admin-server
go run cmd/main.go
```

首次运行会自动创建 `mall_admin.db` 并填充种子数据：
- 管理员：`admin` / `admin123`
- 示例分类、商品、订单

### 2. 启动前端

```bash
cd mall-admin-web
npm install
npm run dev
```

访问 http://localhost:5173 登录体验。

## 后端 API

| 模块 | 端点 | 说明 |
|------|------|------|
| 认证 | POST /api/auth/login | 登录获取双 Token |
| 认证 | POST /api/auth/refresh | 刷新 access token |
| 用户 | GET/POST/PUT /api/users | 用户 CRUD |
| 商品 | GET/POST/PUT/DELETE /api/products | 商品 CRUD |
| 分类 | GET/POST/PUT/DELETE /api/categories | 分类 CRUD |
| 订单 | GET/PUT /api/orders | 订单查询 + 状态更新 |
| 看板 | GET /api/dashboard/stats | 汇总统计 |
| 看板 | GET /api/dashboard/trends | 销售趋势 |
| 角色 | GET/POST/PUT/DELETE /api/roles | 角色 CRUD |

## 工程化亮点

- ESLint + Prettier + Husky + lint-staged 代码规范流水线
- Axios 请求/响应拦截器 + Token 过期自动刷新 + 并发请求队列
- 后端三层架构 (handler → service → repository)，职责清晰
- 统一 API 响应格式 `{ code, msg, data }` + 分页 `{ list, total, page, size }`

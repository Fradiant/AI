## Vue + Go Todo 示例项目

这是一个从零搭建的前后端分离项目示例：

- **前端**：`frontend` - Vue3 + Vite + Vue Router + Pinia
- **后端**：`backend` - Go + Gin，使用更规范的 `cmd/` + `internal/` 结构，并提供 Todo CRUD 示例接口

---

### 后端结构（Go + Gin + MySQL）

- `backend/go.mod`：Go 模块定义
- `backend/cmd/api/main.go`：应用入口，启动 HTTP 服务，初始化数据库连接（MySQL）
- `backend/internal/api/router.go`：Gin 路由和中间件（包含 CORS、健康检查等）
- `backend/internal/todo/todo.go`：Todo 领域模型 + 仓储接口 + GORM（MySQL）实现 + HTTP 处理函数

后端暴露的主要接口：

- `GET /api/health`：健康检查
- `GET /api/todos`：获取 Todo 列表
- `POST /api/todos`：创建 Todo（`{ "title": "任务标题" }`）
- `PUT /api/todos/:id`：更新 Todo（`{ "title": "任务标题", "completed": true }`）
- `DELETE /api/todos/:id`：删除 Todo

#### 启动后端

1. 安装依赖（在 `backend` 目录）：

```powershell
cd backend
go get github.com/gin-gonic/gin github.com/gin-contrib/cors
go get gorm.io/gorm gorm.io/driver/mysql
```

2. 在 MySQL 中创建数据库（示例使用数据库名 `ai_todos`）：

```sql
CREATE DATABASE ai_todos CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

3. 配置连接串（可选但推荐）：在系统环境变量或启动命令中设置 `MYSQL_DSN`，例如：

```powershell
$env:MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/ai_todos?charset=utf8mb4&parseTime=True&loc=Local"
```

4. 启动服务：

```powershell
go run ./cmd/api
```

服务默认监听：`http://localhost:8080`

---

### 前端结构（Vue3 + Vite）

- `frontend/package.json`：前端依赖与脚本
- `frontend/vite.config.js`：Vite 配置，开发时将 `/api` 代理到 `http://localhost:8080`
- `frontend/index.html`：应用入口 HTML
- `frontend/src/main.js`：Vue 应用入口，挂载 Pinia 与 Router
- `frontend/src/App.vue`：应用布局与导航
- `frontend/src/router/index.js`：路由配置（首页 + Todo 列表）
- `frontend/src/store/todoStore.js`：Pinia Store，与后端 Todo 接口交互
- `frontend/src/views/HomeView.vue`：概览页，展示后端健康状态等
- `frontend/src/views/TodoListView.vue`：Todo 列表页，支持增删改查
- `frontend/src/style.css`：全局样式，带一点现代化暗色风格

#### 启动前端

1. 安装依赖（在 `frontend` 目录）：

```powershell
cd frontend
npm install
```

2. 启动开发服务器：

```powershell
npm run dev
```

前端默认运行在：`http://localhost:5173`

> 开发环境下，前端通过 Vite 的代理功能，把对 `/api` 的请求转发到 `http://localhost:8080`，因此无需在前端硬编码后端地址。

---

### 本地联调步骤

1. 打开一个终端，启动 Go 后端：

```powershell
cd backend
go run ./cmd/api
```

2. 打开第二个终端，启动 Vue 前端：

```powershell
cd frontend
npm install
npm run dev
```

3. 浏览器访问：

- `http://localhost:5173`：首页，可看到后端健康状态
- `http://localhost:5173/todos`：Todo 列表页，可通过前端操作完整体验 Todo CRUD

---

### 后续可扩展方向

- **持久化存储**：将内存仓储替换为数据库（MySQL/PostgreSQL/SQLite），在 `internal/todo` 中抽象接口再实现具体仓储。
- **配置管理**：使用环境变量或配置文件控制端口、数据库连接等（例如引入 `spf13/viper`）。
- **用户系统**：在后端增加用户/登录模块，前端引入路由守卫做权限控制。
- **API 文档**：接入 Swagger（如 `swaggo`），自动生成接口文档。


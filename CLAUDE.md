# HotGo B端管理后台

## 项目概述

- **项目类型**：B端管理后台（前后端分离）
- **技术栈**：
  - 后端：GoFrame v2 + MySQL + Casbin + JWT
  - 前端：Vue3 + NaiveUI + TypeScript + Vite
- **开发模式**：AI 主导，你验收；先确认方案，再动手
- **部署方式**：本地开发 → 手动部署到宝塔

---

## 项目结构

```
hotgo/
├── server/           # 后端（Go）
│   ├── api/          # 请求/响应结构定义
│   ├── controller/   # HTTP handler（薄）
│   ├── service/      # 业务逻辑注册
│   ├── logic/        # 实际业务逻辑（主要改这里）
│   ├── dao/          # 数据访问层
│   └── internal/
│       └── model/    # 数据模型
│
└── web/              # 前端（Vue3）
    ├── src/
    │   ├── api/      # API 调用
    │   ├── views/    # 页面组件
    │   ├── components/  # 通用组件
    │   ├── hooks/    # Composables
    │   ├── types/    # 类型定义
    │   └── utils/    # 工具函数
    └── tests/        # 测试文件
```

---

## 命名规范

### 前端

| 类型 | 规范 | 示例 |
|------|------|------|
| 组件文件 | PascalCase，Page/Modal 结尾 | `UserListPage.vue`、`UserModal.vue` |
| Composables | use 开头 | `useAuth.ts`、`useUserList.ts` |
| API 模块 | 小写 + 下划线 | `user.ts`、`member.ts` |
| 类型定义 | PascalCase | `UserInfo`、`LoginReq` |

### 后端

| 类型 | 规范 | 示例 |
|------|------|------|
| Logic 结构体 | s 开头 | `sAdminMember`、`sUserRole` |
| API 路径 | /模块名/动作 | `/member/list`、`/user/edit` |
| 数据库表 | admin_ 开头 | `admin_member`、`admin_role` |

---

## 开发流程

1. **需求确认**：先讨论需求，明确方案
2. **方案确认**：AI 提出实现方案，你审批
3. **代码实现**：AI 写代码
4. **验证**：
   - 前端：`vue-tsc --noEmit && eslint src/ && vitest run`
   - 后端：`go vet ./... && golangci-lint run && go test ./...`
5. **你验收**：本地测试确认功能正常

---

## 禁止事项

- **不要自动提交代码** — 提交前必须等你明确要求
- **不要改 entity/ 目录下的文件** — 数据库实体由 ORM 自动生成
- **不要用代码生成器** — 全部手写，保持可控

---

## 验证命令

### 前端
```bash
cd web
vue-tsc --noEmit          # 类型检查
eslint src/ --max-warnings 0  # Lint 检查
vitest run                 # 测试
```

### 后端
```bash
cd server
go vet ./...               # 静态分析
golangci-lint run         # Lint 检查
go test ./... -cover      # 测试 + 覆盖率
```

---

## 数据库

- ORM：GoFrame gdb
- 实体定义：`server/internal/model/entity/`
- 迁移：暂无，使用已有表结构

---

## 常用命令

### 后端
```bash
cd server
go run .                  # 开发运行
go build .                # 打包
make test                 # 测试
make lint                 # Lint
```

### 前端
```bash
cd web
pnpm install             # 安装依赖
pnpm dev                 # 开发运行
pnpm build               # 构建
```

---

## 参考风格

CRUD 风格参考 HotGo 现有代码：
- `server/internal/controller/admin/admin/role.go`
- `server/internal/logic/admin/role.go`
- `server/api/admin/role/role.go`

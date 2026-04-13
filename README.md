# DeepAudit Go

DeepAudit 的 Go 语言重写版本，使用 Fiber + GORM 构建的高性能后端服务。

## 技术栈

- **Web 框架**: Fiber v2 (Go 最快的 Web 框架)
- **ORM**: GORM (Go 成熟的 ORM 库)
- **数据库**: PostgreSQL 15+
- **LLM 集成**: go-openai (支持 OpenAI/DeepSeek/Claude 等)
- **PDF 生成**: gofpdf

## 功能特性

- Multi-Agent 智能审计编排 (Orchestrator/Recon/Analysis/Verification)
- RAG 知识库增强漏洞检测
- 规则引擎 + LLM 双重分析
- 即时代码分析
- 项目管理与团队协作
- PDF 报告导出

## 项目结构

```
deepaudit-go/
├── cmd/server/main.go           # 入口文件
├── internal/
│   ├── agent/                   # Multi-Agent 核心
│   │   ├── core/               # 核心类型定义
│   │   └── agents/             # Agent 实现
│   ├── config/                 # 配置管理
│   ├── handler/                # HTTP 处理器
│   ├── middleware/             # 中间件
│   ├── model/                 # 数据模型
│   ├── rag/                   # RAG 知识库
│   ├── repository/            # 数据访问层
│   ├── router/                # 路由配置
│   └── service/               # 业务逻辑
│       ├── llm/              # LLM 服务
│       └── scanner/           # 扫描服务
├── pkg/response/               # 统一响应
├── frontend/                   # TypeScript API 客户端
├── docker-compose.yml
├── Dockerfile
└── .env.example
```

## 快速开始

### 使用 Docker (推荐)

```bash
# 克隆并启动
git clone https://github.com/nihaodg/go-daishen.git
cd go-daishen

# 启动服务
LLM_API_KEY=your-api-key docker-compose up -d

# 查看日志
docker-compose logs -f server

# 访问 http://localhost:8000/health 验证
```

### 本地开发

```bash
# 1. 安装依赖
go mod download

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env 填入您的配置

# 3. 启动 PostgreSQL
docker run -d \
  --name deepaudit-db \
  -e POSTGRES_PASSWORD=postgres123 \
  -e POSTGRES_DB=deepaudit \
  -p 5432:5432 \
  postgres:15-alpine

# 4. 运行服务
go run ./cmd/server
```

## API 端点

### 认证
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| POST | /api/v1/auth/register | 用户注册 |
| POST | /api/v1/auth/login | 用户登录 |
| GET | /api/v1/auth/profile | 获取用户信息 |
| PUT | /api/v1/auth/profile | 更新用户信息 |
| POST | /api/v1/auth/change-password | 修改密码 |

### 即时分析
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| POST | /api/v1/scan/instant | 代码即时分析 |
| GET | /api/v1/scan/instant/history | 获取分析历史 |
| DELETE | /api/v1/scan/instant/history/:id | 删除单条记录 |
| DELETE | /api/v1/scan/instant/history | 清空历史 |
| GET | /api/v1/scan/instant/history/:id/report/pdf | 导出 PDF |

### 项目管理
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| POST | /api/v1/projects/ | 创建项目 |
| GET | /api/v1/projects/ | 获取项目列表 |
| GET | /api/v1/projects/:id | 获取项目详情 |
| PUT | /api/v1/projects/:id | 更新项目 |
| DELETE | /api/v1/projects/:id | 删除项目 |

### 审计任务
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| POST | /api/v1/tasks/ | 创建任务 |
| GET | /api/v1/tasks/ | 获取任务列表 |
| GET | /api/v1/tasks/:id | 获取任务详情 |
| GET | /api/v1/tasks/:id/issues | 获取任务问题 |

### Agent 任务
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| POST | /api/v1/agent-tasks/ | 创建 Agent 审计任务 |
| GET | /api/v1/agent-tasks/ | 获取 Agent 任务列表 |
| GET | /api/v1/agent-tasks/:id | 获取任务详情 |
| GET | /api/v1/agent-tasks/:id/findings | 获取发现的问题 |
| POST | /api/v1/agent-tasks/quick-scan | 快速扫描 |

### 规则管理
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| GET | /api/v1/rules/ | 获取规则列表 |
| GET | /api/v1/rules/:id | 获取规则详情 |
| POST | /api/v1/rules/ | 创建规则 |
| PUT | /api/v1/rules/:id | 更新规则 |
| DELETE | /api/v1/rules/:id | 删除规则 |

### 提示词模板
| 方法 | 路径 | 描述 |
|:---|:---|:---|
| GET | /api/v1/prompts/ | 获取模板列表 |
| GET | /api/v1/prompts/:id | 获取模板详情 |
| POST | /api/v1/prompts/ | 创建模板 |
| PUT | /api/v1/prompts/:id | 更新模板 |
| DELETE | /api/v1/prompts/:id | 删除模板 |
| POST | /api/v1/prompts/:id/set-default | 设为默认模板 |
| POST | /api/v1/prompts/test | 测试模板 |

## 环境变量

| 变量 | 描述 | 默认值 |
|:---|:---|:---|
| SERVER_PORT | 服务器端口 | 8000 |
| DB_HOST | 数据库主机 | localhost |
| DB_PORT | 数据库端口 | 5432 |
| DB_USER | 数据库用户 | postgres |
| DB_PASSWORD | 数据库密码 | postgres |
| DB_NAME | 数据库名称 | deepaudit |
| JWT_SECRET | JWT 密钥 | (需设置) |
| LLM_PROVIDER | LLM 提供者 | openai |
| LLM_API_KEY | LLM API Key | (需设置) |
| LLM_BASE_URL | LLM API 地址 | https://api.openai.com/v1 |
| LLM_MODEL | LLM 模型 | gpt-4o |

## 开发指南

```bash
# 运行测试
go test ./...

# 代码格式化
go fmt ./...

# 代码检查
go vet ./...
```

## 默认账号

- 邮箱: admin@deepaudit.local
- 密码: admin123

## License

AGPL-3.0

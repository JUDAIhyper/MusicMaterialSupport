# 🎵 Music Support

音乐类检索工具 — 搜索音乐人/专辑/单曲，获取关联的生平事迹、创作背景、乐理分析和乐评资料。

## 技术栈

| 层 | 技术 |
|---|---|
| **后端** | Go 1.23+ / Gin / Provider 模式 |
| **前端** | React 19 / TypeScript / Vite / shadcn/ui |
| **数据源** | Firecrawl (可扩展) |
| **部署** | Docker Compose / Nginx 反向代理 |

## 架构

```
┌─────────────────────────────────────────────────────────┐
│                    Nginx (port 80)                       │
│              ┌──────────┬──────────────┐                │
│              │ / → 前端  │ /api/ → 后端  │                │
│              └──────────┴──────────────┘                │
└─────────────────────────────────────────────────────────┘
                        │
          ┌─────────────┴─────────────┐
          │                           │
    ┌─────┴─────┐            ┌────────┴────────┐
    │  React SPA │            │  Go API Server  │
    │  (Vite)    │            │  (Gin :8080)    │
    └────────────┘            └────────┬────────┘
                                       │
                              ┌────────┴────────┐
                              │   Service Layer  │
                              │  (并发聚合+缓存)  │
                              └────────┬────────┘
                                       │
                              ┌────────┴────────┐
                              │ Provider Registry│
                              ├─────────────────┤
                              │ FirecrawlProvider│ ← 当前实现
                              │ MusicBrainz*     │ ← 预留扩展
                              │ Spotify*         │ ← 预留扩展
                              └─────────────────┘
```

## 快速开始

### 方式一：Docker 一键部署（推荐）

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env，填入 FIRECRAWL_API_KEY

# 2. 一键启动
docker compose up -d --build

# 3. 访问
# 浏览器打开 http://localhost
```

### 方式二：本地开发

**前置要求：** Go 1.23+, Node.js 20+

```bash
# 终端 1：启动后端
cd backend
export FIRECRAWL_API_KEY=your_key_here
go run cmd/server/main.go

# 终端 2：启动前端
cd frontend
npm install
npm run dev

# 访问 http://localhost:5173
```

## 环境变量

| 变量 | 说明 | 默认值 |
|---|---|---|
| `FIRECRAWL_API_KEY` | Firecrawl API 密钥（必需） | - |
| `PORT` | 服务端口 | `8080` |
| `CACHE_TTL_MINUTES` | 缓存过期时间（分钟） | `30` |

获取 Firecrawl API Key: https://www.firecrawl.dev/

## API

```
GET /api/v1/search?q=<query>&type=<artist|album|track>

Response:
{
  "query": "Radiohead",
  "type": "artist",
  "title": "Radiohead",
  "biography": { "title": "📖 生平事迹", "content": "..." },
  "creative_background": { "title": "🎨 创作背景", "content": "..." },
  "music_theory": { "title": "🎼 乐理分析", "content": "..." },
  "reviews": { "title": "⭐ 乐评资料", "content": "..." },
  "sources": [{ "title": "...", "url": "..." }]
}
```

## 扩展新数据源

实现 `provider.Provider` 接口即可：

```go
// internal/provider/spotify/spotify.go
type Provider struct { ... }

func (p *Provider) Name() string { return "spotify" }
func (p *Provider) Search(ctx context.Context, req model.SearchRequest) (*model.ProviderResult, error) {
    // 实现搜索逻辑
}

// 在 cmd/server/main.go 中注册
registry.Register(spotify.NewProvider(clientID, clientSecret))
```

## 项目结构

```
MusicSupport/
├── backend/
│   ├── cmd/server/main.go          # 入口
│   ├── internal/
│   │   ├── handler/                # HTTP 处理器
│   │   ├── service/                # 业务聚合层
│   │   ├── provider/               # 数据源抽象
│   │   │   └── firecrawl/          # Firecrawl 实现
│   │   ├── model/                  # 数据模型
│   │   └── cache/                  # 内存缓存
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── pages/                  # 搜索页、结果页
│   │   ├── components/ui/          # shadcn/ui 组件
│   │   ├── lib/                    # API 客户端、工具
│   │   └── types/                  # TypeScript 类型
│   └── Dockerfile
├── nginx/nginx.conf                # 反向代理配置
├── docker-compose.yml
├── Makefile
└── .env.example
```

## License

MIT

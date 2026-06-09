# 文件监控工具 (File Monitor)

基于 Go + Vue3 的桌面 webview 应用，支持同时监控多个文件，检测到修改时间或文件大小变化时自动复制到目标文件夹。配置自动持久化到 `~/.file-monitor/config.json`，下次启动自动恢复。

## 技术栈

- **后端**: Go 1.21+
- **前端**: Vue 3 + Vite
- **桌面容器**: [webview/webview_go](https://github.com/webview/webview_go)（macOS 使用 WKWebView）

## 快速开始

### 前置要求

- Go 1.21+
- Node.js 18+
- macOS / Windows / Linux（桌面环境）
- `librsvg`（SVG → ICNS 转换，macOS 打包用）：`brew install librsvg`
- `create-dmg`（生成 DMG 安装镜像）：`brew install create-dmg`

### 构建

```bash
# 1. 构建前端
cd frontend
npm install
npm run build

# 2. 构建后端
cd ..
go build -ldflags="-X 'file-monitor/server.Version=$(cat VERSION)' -X 'file-monitor/server.BuildTime=$(date -u '+%Y-%m-%dT%H:%M:%SZ')'" -o file-monitor .
```

### 运行

```bash
./file-monitor
```

### 打包为 macOS .app

```bash
# 一键打包（构建前端 + 编译 + 封装 .app）
make package
```

产物位于 `build/FileMonitor.app/`，可直接双击运行或拖入 `/Applications`。

如需 DMG 安装镜像：

```bash
# 需要先安装 create-dmg: brew install create-dmg
make dmg
```

产物位于 `build/文件监控工具-<VERSION>.dmg`。

`.app` 目录结构：

```
FileMonitor.app/
└── Contents/
    ├── Info.plist            # Bundle 元信息
    ├── MacOS/
    │   └── file-monitor      # Go 二进制
    └── Resources/
        ├── dist/             # Vue3 前端
        └── icon.icns         # 应用图标
```

## 版本管理

项目采用语义化版本（[SemVer](https://semver.org/lang/zh-CN/)），版本号存储在 `VERSION` 文件中。

```bash
# 查看当前版本
cat VERSION

# 发布新版本时更新版本号
echo "1.1.0" > VERSION
```

构建时通过 `-ldflags` 将版本号和构建时间注入二进制：

```bash
VERSION=$(cat VERSION)
go build \
  -ldflags="-X 'file-monitor/server.Version=${VERSION}' -X 'file-monitor/server.BuildTime=$(date -u '+%Y-%m-%dT%H:%M:%SZ')'" \
  -o file-monitor .
```

应用启动后，窗口标题栏会显示版本号，也可通过 API 获取：

```
GET /api/version → {"version":"1.0.0","buildTime":"2026-05-21T02:00:00Z"}
```

## 项目结构

```
├── main.go                 # 入口：HTTP 服务 + webview 窗口
├── server/
│   ├── api.go              # REST API 路由
│   ├── monitor.go          # 文件监控 + 复制逻辑
│   ├── config.go           # 配置持久化（~/.file-monitor/config.json）
│   ├── dialog.go           # macOS 原生文件选择对话框
│   └── version.go          # 版本号占位（构建时注入）
├── frontend/
│   └── src/
│       ├── App.vue         # 主布局 + 数据流
│       └── components/
│           ├── PathConfig.vue      # 路径配置
│           ├── MonitorControl.vue  # 监控控制
│           └── ActivityLog.vue     # 操作日志
├── dist/                   # 前端构建产物
├── app.svg                  # 应用图标源文件
├── VERSION                 # 版本号文件
├── Makefile                # 构建脚本
└── build/
    ├── Info.plist          # macOS Bundle 配置
    └── package.sh          # .app 打包脚本
```

## API 接口

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/config` | GET | 获取当前路径配置（sourcePaths 为数组） |
| `/api/config` | POST | 设置源文件路径列表和目标文件夹 |
| `/api/monitor/start` | POST | 启动监控 |
| `/api/monitor/stop` | POST | 停止监控 |
| `/api/status` | GET | 获取运行状态（含 fileCount） |
| `/api/logs` | GET | 获取操作日志 |
| `/api/select-file` | POST | 打开单文件选择对话框 |
| `/api/select-files` | POST | 打开多文件选择对话框 |
| `/api/select-folder` | POST | 打开文件夹选择对话框 |
| `/api/version` | GET | 获取版本信息 |

## 监控逻辑

- 每 2 秒轮询所有源文件状态
- 比对每个文件的 `ModTime`（修改时间）和 `Size`（文件大小）
- 任一文件变化即触发该文件的复制
- 复制后保留原始文件的修改时间
- 首次启动不触发复制（仅记录基准值）
- 支持同时监控多个源文件

## 开发模式

```bash
# 终端 1：启动前端开发服务器
cd frontend && npm run dev

# 终端 2：启动 Go 服务 + webview
VITE_DEV=http://localhost:5173 go run .
```

## 许可

MIT

# gemini-coder-mcp

[English](README.md) | **简体中文**

[![CI](https://github.com/niangao97/gemini-coder-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/niangao97/gemini-coder-mcp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/niangao97/gemini-coder-mcp?display_name=tag)](https://github.com/niangao97/gemini-coder-mcp/releases)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

把 Gemini Task 模式变成本地编程助手。`gemini-coder-mcp` 是一个跨平台单文件 Go 程序，内置标准 MCP 服务、OAuth 2.1、工作区隔离工具和引导式控制台；运行时不需要 Node.js 或 Python。

仓库地址：[https://github.com/niangao97/gemini-coder-mcp](https://github.com/niangao97/gemini-coder-mcp)

![中文三步上手向导](docs/screenshots/01-wizard-chinese.png)

## 界面截图

| 实时日志与统一 Diff | 危险命令审批 |
| --- | --- |
| ![实时调用日志与一键撤回](docs/screenshots/02-diff-and-activity.png) | ![危险命令审批横幅](docs/screenshots/03-command-approval.png) |

## 使用前提与 Google 官方限制

自定义 Connected Apps 是 Google 提供的功能，本项目无法改变 Google 的开放范围。详见 [Connect & manage custom apps for Gemini Apps](https://support.google.com/gemini/answer/17209137?hl=en)。

> **Google 官方限制（以 Google 文档为准）：**
>
> - 自定义 Connected Apps 目前官方支持 **Gemini 网页版（`gemini.google.com`）和移动端**。Windows 桌面端 **尚未被 Google 正式列入**。连接器关联到你的 Google 账号后，会共用该账号的 Gemini 额度。
> - Google 目前要求 **美国** 地区、Gemini 界面为 **英文**、**个人 Google 账号**、年满 **18 岁**，并且 **开启 History（活动记录）**。
> - 自定义应用只能在 Gemini 网页端连接：**设置 → 关联应用 / Connected Apps → 自定义应用**。连接后，网页端和移动端都可以使用。
> - Google 不会控制、监控或保护第三方 MCP 服务器。你需要自行监督该 MCP 服务器。

你还需要一台能运行发行版二进制的电脑，以及一个公网 HTTPS 地址，让 Google 的服务器访问 `/mcp`。控制台可以创建免费的 Cloudflare Quick Tunnel。

## 三步上手

### 1. 下载或构建

从 [GitHub Releases](https://github.com/niangao97/gemini-coder-mcp/releases) 下载对应平台文件：

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `gemini-coder-mcp-windows-amd64.exe` |
| Windows ARM64 | `gemini-coder-mcp-windows-arm64.exe` |
| macOS Apple Silicon | `gemini-coder-mcp-darwin-arm64` |
| macOS Intel | `gemini-coder-mcp-darwin-amd64` |
| Linux x64 | `gemini-coder-mcp-linux-amd64` |

或从源码构建：

```bash
git clone https://github.com/niangao97/gemini-coder-mcp.git
cd gemini-coder-mcp
CGO_ENABLED=0 go build -o gemini-coder-mcp .
```

### 2. 启动程序并打开免费隧道

双击程序，或不带子命令直接运行。控制台默认打开 `http://127.0.0.1:8765`；如果端口被占用，会自动尝试后续端口。

1. 选择项目文件夹。
2. 如果还没有 `cloudflared`，点击 **一键下载 cloudflared**。
3. 启动免费临时隧道。程序会用 Cloudflare 官方客户端走 HTTP/2，并显示 `https://<随机名>.trycloudflare.com/mcp`。

临时地址无需注册任何账号即可立刻使用；每次重启软件或电脑后地址会更新，届时只需回到控制台点「重新复制链接」，在 Gemini 的自定义连接器里替换一下 URL 即可（3 秒完成）。

### 3. 连接 Gemini

1. 打开 [https://gemini.google.com](https://gemini.google.com)。
2. 进入 **设置 → 关联应用 / Connected Apps → 自定义应用**。
3. 粘贴 MCP 地址并继续。
4. 在授权页确认客户端名称和工作区范围，点击 **批准**。
5. 切换到 **Task 模式**，用 `@` 选中该自定义应用，并粘贴下面的推荐编程指令。

## 固定域名隧道

如果你已经有 Cloudflare Named Tunnel，打开「固定域名」页，粘贴 Token 和主机名后启动。之后重启 URL 保持不变。

如果 Tailscale Funnel 或自建反向代理已经提供 `https://你的域名/mcp`，使用自定义 HTTPS 页即可。此模式下本程序不会再启动隧道。

## 命令行

```bash
./gemini-coder-mcp
./gemini-coder-mcp --workspace /path/to/project --port 8765 --lang zh --no-browser
./gemini-coder-mcp version
./gemini-coder-mcp doctor
```

| 参数 / 命令 | 含义 |
| --- | --- |
| `--workspace DIR` | Gemini 可以访问的项目文件夹 |
| `--port 8765` | 本地 HTTP 端口；被占用时自动后移 |
| `--no-browser` | 不自动打开控制台 |
| `--lang zh\|en` | 控制台语言 |
| `version` | 打印版本 |
| `doctor` | 检查配置、Git、ripgrep、cloudflared 和 8765 端口 |

配置、OAuth 客户端/令牌、文件快照，以及可选的 `cloudflared`，都保存在 `~/.gemini-coder-mcp/`。

## 推荐编程指令（Antigravity 风格）

```text
你是一个通过 gemini-coder-mcp 工具在用户所选本地工作区中工作的编程助手。

请按 Antigravity 风格执行：
1. 先检查：调用 workspace_info、list_dir、search_code、read_file，弄清仓库结构后再改代码。
2. 提出一个简短计划（3-6 步），然后开始实现。
3. 做最小必要修改，优先使用 edit_file，避免无必要的整文件重写。
4. 修改后用 run_command 运行相关测试或构建。
5. 如果测试失败，阅读错误、修复原因并重试，直到通过或能明确说明阻塞原因。
6. 不要读取或写入工作区以外的路径。危险命令会等待用户在本地面板点击允许或拒绝。
7. 完成后用简洁中文总结改动与验证结果。
```

控制台提供「一键复制推荐编程指令」按钮，可按当前语言复制中文或英文版本。

## 工具一览

| 工具 | 作用 |
| --- | --- |
| `workspace_info` | 工作区路径、操作系统、Shell、Git 摘要 |
| `list_dir` | 限深度目录树，默认跳过 `.git`、`node_modules`、`dist`、`build`、`.venv` |
| `search_code` | 字面量或正则搜索（有 `rg` 时优先使用，否则纯 Go 回退） |
| `read_file` | 带行号的分页阅读 |
| `edit_file` | 精确查找替换，生成 unified diff，并保存快照 |
| `write_file` | 创建或覆盖文件，生成 diff 和快照 |
| `delete_file` | 删除文件并保存快照 |
| `run_command` | 在工作区运行命令，带超时和输出截断 |
| `git_status` / `git_diff` / `git_log` | 只读 Git |

## 合规与安全模型

`gemini-coder-mcp` 是 **100% 标准的本地自托管 MCP + OAuth 2.1（PKCE）服务器**，使用 Google 官方 Connected Apps / 自定义 MCP 连接器协议。它 **不会** 抓取 Gemini 页面、提取 Cookie，也 **不会** 绕过额度。

- HTTP 服务只绑定 `127.0.0.1`。
- 文件工具使用 `filepath.EvalSymlinks` 解析路径，拒绝工作区以外的读写删，包括符号链接逃逸。
- `/mcp` 需要 OAuth 2.1 Bearer Token。未授权请求返回 `401`，并在 `WWW-Authenticate` 中指向资源元数据。
- OAuth 使用授权码 + PKCE `S256`、动态客户端注册和 refresh token。为配合 Gemini 的持久关联，刷新时不轮换 refresh token。
- 本地控制台、文件夹浏览、撤回和审批接口只接受本机 Host。
- 每次创建/修改/删除都会保存快照。控制台展示实时 unified diff，并提供一键 **撤回**。
- 高风险命令（如 `rm -rf`、`del /s`、`curl | sh`、`git push --force`、`sudo` 等）默认等待你点 **允许** 或 **拒绝**。
- **暂停** 会立刻让新的工具调用失败，并取消正在运行的命令。
- Shell 命令从工作区目录启动。Shell 不是内核级沙箱：如果你批准了命令，它仍可能访问机器上的其他位置。

你需要自行监督本地访问。请把公网 MCP 地址当作敏感入口，保持审批开启，并在不用时于 Gemini 中断开该自定义应用。

## MCP 与 OAuth 端点

- `POST/GET/DELETE /mcp` — Streamable HTTP MCP（JSON-RPC 2.0）
- `GET /.well-known/oauth-protected-resource`
- `GET /.well-known/oauth-protected-resource/mcp`
- `GET /.well-known/oauth-authorization-server`
- `POST /oauth/register` — RFC 7591
- `GET/POST /oauth/authorize` — PKCE 授权页
- `POST /oauth/token` — `authorization_code` 与 `refresh_token`
- `POST /oauth/revoke`

支持的 MCP 协议版本：`2024-11-05`、`2025-03-26`、`2025-06-18`。

## 开发

```bash
go test -race ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
```

## 许可证

MIT，见 [LICENSE](LICENSE)。

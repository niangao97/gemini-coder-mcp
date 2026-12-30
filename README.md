# gemini-coder-mcp

**English** | [简体中文](README_CN.md)

[![CI](https://github.com/niangao97/gemini-coder-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/niangao97/gemini-coder-mcp/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/niangao97/gemini-coder-mcp?display_name=tag)](https://github.com/niangao97/gemini-coder-mcp/releases)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Turn Gemini Task mode into a local coding agent. `gemini-coder-mcp` is a single cross-platform Go binary that exposes a standard MCP server, embedded OAuth 2.1, a workspace-jailed toolset, and a guided dashboard — no Node.js or Python required at runtime.

Repository: [https://github.com/niangao97/gemini-coder-mcp](https://github.com/niangao97/gemini-coder-mcp)

![Chinese onboarding wizard](docs/screenshots/01-wizard-chinese.png)

## Screenshots

| Live activity and unified diff | Dangerous-command approval |
| --- | --- |
| ![Activity log and rollback](docs/screenshots/02-diff-and-activity.png) | ![Command approval banner](docs/screenshots/03-command-approval.png) |

## Prerequisites and official Gemini limitations

Custom Connected Apps are a Google feature. This project cannot change Google's eligibility rules. See [Connect & manage custom apps for Gemini Apps](https://support.google.com/gemini/answer/17209137?hl=en).

> **Official Google limits (as documented by Google):**
>
> - Custom Connected Apps are currently officially supported on **Gemini Web (`gemini.google.com`) and the Gemini mobile app**. The Windows desktop app is **not officially listed** by Google yet. After a connector is linked to your Google account, it shares that account's Gemini quota.
> - Google currently requires a **US** region, an **English** Gemini interface, a **personal Google account**, age **18+**, and **History turned on**.
> - Custom apps can only be connected in the Gemini web app: **Settings → Connected Apps → Custom apps**. Once connected, they are available on both Gemini Web and mobile.
> - Google does not control, monitor, or secure third-party MCP servers. You are responsible for supervising the MCP server.

You also need a machine that can run the release binary, and a public HTTPS URL so Google's servers can reach `/mcp`. The dashboard can create a free Cloudflare Quick Tunnel for that.

## Quick start

### 1. Download or build

Download a binary from [GitHub Releases](https://github.com/niangao97/gemini-coder-mcp/releases):

| Platform | Artifact |
| --- | --- |
| Windows x64 | `gemini-coder-mcp-windows-amd64.exe` |
| Windows ARM64 | `gemini-coder-mcp-windows-arm64.exe` |
| macOS Apple Silicon | `gemini-coder-mcp-darwin-arm64` |
| macOS Intel | `gemini-coder-mcp-darwin-amd64` |
| Linux x64 | `gemini-coder-mcp-linux-amd64` |

Or build from source:

```bash
git clone https://github.com/niangao97/gemini-coder-mcp.git
cd gemini-coder-mcp
CGO_ENABLED=0 go build -o gemini-coder-mcp .
```

### 2. Launch and start the free tunnel

Double-click the binary, or run it with no subcommand. The dashboard opens at `http://127.0.0.1:8765` (the next free port is used if 8765 is busy).

1. Choose the project folder.
2. If `cloudflared` is missing, click **Download cloudflared**.
3. Start the free Quick Tunnel. The app runs Cloudflare's official client over HTTP/2 and shows `https://<random>.trycloudflare.com/mcp`.

The temporary hostname changes after a restart. Copy the new URL and replace it in the Gemini custom connector.

### 3. Connect Gemini

1. Open [https://gemini.google.com](https://gemini.google.com).
2. Go to **Settings → Connected Apps → Custom apps**.
3. Paste the MCP URL and continue.
4. On the consent page, confirm the client name and workspace, then click **Approve**.
5. Switch to **Task** mode, `@`-mention the custom app, and paste the recommended prompt below.

## Fixed domain tunnel

If you already have a Cloudflare Named Tunnel, open the **Fixed domain** tab, paste the tunnel token and hostname, and start it. The MCP URL then stays the same across restarts.

If Tailscale Funnel or your own reverse proxy already publishes `https://your-host/mcp`, use the custom HTTPS tab. This app will not start a tunnel in that mode.

## CLI

```bash
./gemini-coder-mcp
./gemini-coder-mcp --workspace /path/to/project --port 8765 --lang en --no-browser
./gemini-coder-mcp version
./gemini-coder-mcp doctor
```

| Flag / command | Meaning |
| --- | --- |
| `--workspace DIR` | Project folder Gemini may access |
| `--port 8765` | Local HTTP port; falls forward if busy |
| `--no-browser` | Do not open the dashboard automatically |
| `--lang zh\|en` | Dashboard language |
| `version` | Print the version |
| `doctor` | Check config, Git, ripgrep, cloudflared, and port 8765 |

Configuration, OAuth clients/tokens, snapshots, and the optional `cloudflared` binary live in `~/.gemini-coder-mcp/`.

## Recommended Gemini Task prompt

```text
You are a local coding agent working inside the user's selected workspace through gemini-coder-mcp tools.

Follow this Antigravity-style workflow:
1. Inspect first: call workspace_info, list_dir, search_code, and read_file to understand the repo before editing.
2. Propose a short plan (3-6 steps), then implement it.
3. Make minimal edits. Prefer edit_file over rewriting whole files.
4. After changes, run the relevant tests or build with run_command.
5. If tests fail, read the error, fix the cause, and retry until they pass or you can clearly explain the blocker.
6. Never attempt to read or write outside the workspace. Risky commands wait for the user to Allow or Deny in the local dashboard.
7. Finish with a concise summary of changes and verification.
```

The dashboard has a one-click copy button for the Chinese and English prompts.

## Tools

| Tool | Purpose |
| --- | --- |
| `workspace_info` | Workspace root, OS, shell, Git summary |
| `list_dir` | Depth-limited tree; skips `.git`, `node_modules`, `dist`, `build`, `.venv` |
| `search_code` | Literal or regex search (`rg` if present, otherwise pure Go) |
| `read_file` | Line-numbered reader with offset/limit |
| `edit_file` | Exact search-and-replace, unified diff, snapshot |
| `write_file` | Create or overwrite, unified diff, snapshot |
| `delete_file` | Delete a file, snapshot |
| `run_command` | Shell command in the workspace with timeout and truncation |
| `git_status` / `git_diff` / `git_log` | Read-only Git |

## Compliance and security model

`gemini-coder-mcp` is a **100% standard local, self-hosted MCP + OAuth 2.1 (PKCE) server**. It speaks Google's official Connected Apps / custom MCP connector protocol. It does **not** scrape Gemini, extract cookies, or bypass quota.

- The HTTP server binds to `127.0.0.1` only.
- File tools resolve paths with `filepath.EvalSymlinks` and reject anything outside the selected workspace, including symlink escapes.
- `/mcp` requires an OAuth 2.1 bearer token. Unauthenticated requests return `401` with `WWW-Authenticate` pointing at Protected Resource Metadata.
- OAuth uses authorization code + PKCE `S256`, dynamic client registration, and refresh tokens. Refresh tokens are not rotated, matching Gemini persistent linking.
- The local dashboard, folder browser, rollback, and approval APIs accept loopback `Host` headers only.
- Every create/edit/delete stores a snapshot. The dashboard shows a live unified diff and a one-click **Rollback** button.
- Risky commands (`rm -rf`, `del /s`, `curl | sh`, `git push --force`, `sudo`, and similar) wait for **Allow** or **Deny** unless you change the policy.
- **Pause** immediately fails new tool calls and cancels in-flight commands.
- Shell commands start in the workspace directory. A shell is not a kernel sandbox: a command can still reach the rest of the machine if you approve it.

You are responsible for supervising local access. Treat the public MCP URL as a secret capability, keep the approval gate on, and disconnect the custom app in Gemini when you are done.

## MCP and OAuth endpoints

- `POST/GET/DELETE /mcp` — Streamable HTTP MCP (JSON-RPC 2.0)
- `GET /.well-known/oauth-protected-resource`
- `GET /.well-known/oauth-protected-resource/mcp`
- `GET /.well-known/oauth-authorization-server`
- `POST /oauth/register` — RFC 7591
- `GET/POST /oauth/authorize` — PKCE consent page
- `POST /oauth/token` — `authorization_code` and `refresh_token`
- `POST /oauth/revoke`

Supported MCP protocol versions: `2024-11-05`, `2025-03-26`, `2025-06-18`.

## Development

```bash
go test -race ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...
```

## License

MIT. See [LICENSE](LICENSE).

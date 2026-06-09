# zhihu-cli-go

[![Go Version](https://img.shields.io/badge/go-1.21+-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/license-Apache%202.0-green)](LICENSE)

知乎命令行工具 — Go 版。单二进制，无需 Python/Node，在终端搜索问题、查看回答、发布提问/想法/文章/回答、浏览热榜。


## 功能

- **认证** — 二维码扫码登录（终端字符画渲染 + PNG 图片）或手动粘贴 Cookie
- **搜索** — 按关键词搜索问题、回答、文章、用户
- **热榜** — 查看知乎热榜及热门回答
- **问题** — 查看问题详情及答案列表（支持全量拉取 `--all`）
- **回答** — 查看回答详情及评论（`--comments`，默认全部）
- **发布** — 提问、想法、文章、回答，正文均支持 HTML 富文本
- **用户** — 查看用户资料、回答、文章、关注/粉丝
- **推荐** — 首页推荐 Feed（`feed` 摘要 / `feeds` 全文+评论）
- **话题** — 话题详情与热门问题
- **互动** — 赞同/取消、关注/取关问题和用户
- **收藏 & 通知** — 收藏夹列表、通知消息
- **JSON 输出** — 所有数据命令支持 `--json`，方便脚本或 AI Agent 消费
- **浏览器指纹** — 统一 Chrome UA + sec-ch-ua，版本号集中管理，可通过 `.env` 覆盖

## 命令一览

| 分类 | 命令 | 说明 |
|------|------|------|
| Auth | login, logout, status, whoami | 登录、退出、状态检查、查看资料 |
| Read | search, hot, question, answers, answer | 搜索、热榜、问题、答案列表、答案详情 |
| Users | user, user-answers, user-articles | 用户资料、回答列表、文章列表 |
| Social | followers, following, follow-question, follow-user | 粉丝、关注列表、关注问题/用户 |
| Feed | feed, feeds, topic | 推荐摘要、推荐全文+评论、话题详情 |
| Interact | vote | 赞同/取消赞同回答 |
| Create | ask, pin, article, answer-write | 提问、想法、文章、回答（图文混合，富文本支持） |
| Delete | delete-question, delete-pin, delete-article | 删除自己的提问/想法/文章（可 `-y` 跳过确认） |
| Other | collections, collection-items, notifications | 收藏夹、收藏夹内容、通知 |

> 所有数据命令支持 `--json` 输出。

## 安装

需要 Go 1.21+。

```bash
# 安装到 $GOPATH/bin
git clone https://github.com/rpeng666/zhihu-cli-go
cd zhihu-cli-go
make install

# 仅编译当前平台
make build          # 输出 zhihu 或 zhihu.exe（Windows 自动检测）

# 交叉编译 Linux / macOS / Windows
make cross          # 输出到 dist/
```

二维码登录调用知乎官方 API，**无需 Playwright 或浏览器**，单二进制即可运行。

## AI Agent 安装

把下面这段提示词粘贴给 Claude Code 或任何支持工具调用的 AI Agent，它会自动完成安装和配置：

```
请帮我安装 zhihu-cli-go：

1. 克隆仓库：git clone https://github.com/rpeng666/zhihu-cli-go
2. 进入目录，运行 make install 编译并安装到 $GOPATH/bin
3. 将 skill/SKILL.md 复制到当前项目的 .claude/skills/zhihu/SKILL.md
4. 运行 zhihu status 确认安装成功

完成后告诉我如何登录。
```

安装完成后，Claude Code 会自动加载 Skill 文件，之后直接说「帮我看知乎热榜」或「搜索 XX」即可。

## 使用

### 登录

支持三种方式：**扫码**、**粘贴 Cookie**、**环境变量**。

```bash
# 扫码登录（推荐）
# 终端渲染字符画，同时保存 PNG 到 ~/.zhihu-cli/login_qrcode.png
zhihu login

# 粘贴 Cookie（至少包含 z_c0、_xsrf、d_c0）
zhihu login --cookie "z_c0=xxx; _xsrf=yyy; d_c0=zzz"

# 从文件读取 Cookie
zhihu login --cookie-file cookie.txt

# 检查登录状态（不联网）
zhihu status

# 查看当前用户
zhihu whoami
zhihu whoami --json

# 退出登录
zhihu logout
```

### 搜索

```bash
zhihu search "Go 并发"
zhihu search "机器学习" --type topic
zhihu search "张三" --type people
zhihu search "Python" --limit 10 --json
```

### 热榜

```bash
zhihu hot                    # 热榜 + 每条 2 个答案
zhihu hot --limit 10         # 10 条
zhihu hot --answers 5        # 每条 5 个答案
zhihu hot --answers 0        # 仅标题
zhihu hot --json
```

### 问题与回答

```bash
# 问题详情
zhihu question 12345678 --json

# 答案列表
zhihu answers 12345678 --limit 10 --json
zhihu answers 12345678 --sort created --all   # 按时间全量拉取

# 答案详情
zhihu answer 87654321
zhihu answer 87654321 --comments              # 含评论（默认全部）
zhihu answer 87654321 --comments --limit 5    # 限制 5 条评论
zhihu answer 87654321 --json
```

### 用户

```bash
zhihu user someone --json
zhihu user-answers someone --limit 20 --json
zhihu user-articles someone --json
zhihu followers someone --json
zhihu following someone --json
```

### 推荐 & 话题

```bash
zhihu feed --limit 10 --json      # 推荐摘要
zhihu feeds --limit 5             # 推荐全文 + 评论
zhihu feeds --comment-limit 3     # 每条 3 条评论
zhihu topic 19550517 --json       # 话题详情
```

### 互动

```bash
zhihu vote 87654321               # 赞同
zhihu vote 87654321 --neutral     # 取消赞同

zhihu follow-question 12345678    # 关注问题
zhihu follow-question 12345678 --unfollow

zhihu follow-user someone         # 关注用户
zhihu follow-user someone --unfollow
```

### 创作

正文均支持 HTML 富文本（`<p>`、`<strong>`、`<a>`、`<pre>` 等）。较长内容推荐用 `--file` 传入。

```bash
# 提问
zhihu ask "如何学习 Go？"
zhihu ask "什么是协程？" -d "<p>请详细解释</p>" -t 19550517

# 想法
zhihu pin "今天学了什么"
zhihu pin "标题" -c "<p>正文内容</p>"

# 文章
zhihu article "文章标题" "正文内容"
zhihu article "标题" --file body.html -t 19550517

# 回答
zhihu answer-write 12345678 "回答内容"
zhihu answer-write 12345678 --file answer.html

# 带图片（-i 可重复以添加多张）
zhihu pin "标题" -c "正文" -i image1.jpg -i image2.jpg
zhihu article "标题" --file body.html -i cover.jpg

# 删除（-y 跳过确认）
zhihu delete-question 12345678 -y
zhihu delete-pin 98765432 -y
zhihu delete-article 11111111 -y
```

### 收藏 & 通知

```bash
zhihu collections --json
zhihu collection-items 12345678 --limit 20 --json
zhihu notifications --limit 10 --json
```

## 配置（.env）

在项目目录创建 `.env`（参考 `.env.example`），可覆盖所有默认值：

```env
# 跳过登录流程，直接使用 Cookie 字符串
ZHIHU_COOKIE=z_c0=xxx; _xsrf=yyy; d_c0=zzz

# 自定义配置目录（默认 ~/.zhihu-cli）
ZHIHU_CONFIG_DIR=/path/to/dir

# 自定义 Cookie 文件路径
ZHIHU_COOKIE_FILE=/path/to/cookies.json

# 浏览器指纹版本号
ZHIHU_CHROME_VERSION=145

# 扫码超时（秒，默认 120）
ZHIHU_QR_TIMEOUT=120
```

完整变量列表见 [`.env.example`](.env.example)。

## 架构

```
CLI (cobra) → Client (net/http)
                 ↓ API 请求
             Zhihu V4 API → JSON 响应

cmd/zhihu/
  main.go              # 入口，加载 .env
  commands/            # cobra 子命令（auth/content/user/interact/extra）
internal/
  auth/                # QR 登录、Cookie 管理（保存/加载/解析）
  client/              # HTTP 客户端（content/user/interact/decode 分文件）
  config/              # URL 常量、浏览器指纹、路径（全部可通过 env 覆盖）
  display/             # lipgloss 终端渲染
  env/                 # 轻量级 .env 加载器（无第三方依赖）
  model/               # 数据结构
  paginate/            # 泛型分页迭代器 All[T] / Chan[T]
```

## 工作原理

1. **认证** — 扫码登录调用 `/api/v3/account/api/login/qrcode`，轮询 `scan_info`；检测到反爬 403 时自动切换手动确认模式。Cookie 保存至 `~/.zhihu-cli/cookies.json`（权限 0600）。
2. **数据获取** — 使用标准库 `net/http`，携带浏览器指纹头请求知乎 V4 API，获取结构化 JSON。
3. **分页** — 泛型 `paginate.All[T]()` 统一处理所有列表接口的翻页逻辑；`paginate.Chan[T]()` 支持流式消费。
4. **图片上传** — 注册 MD5 hash → 条件上传至阿里云 OSS（HMAC-SHA1 签名）→ 轮询处理状态。

## 注意事项

- Cookie 存储在 `~/.zhihu-cli/cookies.json`，权限 `0600`
- `zhihu status` 只检查本地 Cookie，不发起网络请求
- `zhihu login --cookie` 要求至少包含 `z_c0`、`_xsrf`、`d_c0`
- 用户查询使用 URL Token（知乎个人主页路径末段，如 `zhihu.com/people/xxx` 中的 `xxx`）
- `answers --all` 会自动翻页拉取全部答案，数量多时耗时较长

## 安全设计

- **凭证仅存本地** — Cookie 写入 `~/.zhihu-cli/cookies.json`（0600），不上传至任何第三方
- **全程 HTTPS** — 所有请求仅发往知乎官方域名
- **无密码落地** — 仅支持扫码和 Cookie，不收集账号密码
- **可审计** — 依赖列表在 `go.mod` 中声明，仅 3 个运行时依赖（cobra、lipgloss、go-qrcode）

## 开发

```bash
make test     # 运行测试
make lint     # go vet + staticcheck
make cross    # 交叉编译 Linux/macOS/Windows
make tidy     # go mod tidy + go mod verify
make clean    # 清理构建产物
```

## License

Apache License 2.0

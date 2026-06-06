# zhihu-cli (Go)

知乎命令行工具 — Go 版本。无需浏览器，本地 Cookie 认证，支持 `--json` 输出，方便接入 AI Agent。

## 安装

```bash
# 从源码编译
git clone ...
cd zhihu-cli-go
make install          # 安装到 $GOPATH/bin

# 或直接编译当前平台
make build
```

## 快速上手

```bash
# 1. 登录（扫码）
zhihu login

# 2. 看热榜
zhihu hot

# 3. 看推荐流
zhihu feeds

# 4. 搜索
zhihu search "golang 并发"

# 5. 查看问题和答案
zhihu question 12345678
zhihu answers 12345678 --limit 10

# 6. 查看答案详情（含评论）
zhihu answer 98765432 --comments
```

## 命令一览

### 认证

| 命令 | 说明 |
|------|------|
| `zhihu login` | 扫码登录（默认） |
| `zhihu login --cookie "..."` | 粘贴 Cookie 登录 |
| `zhihu logout` | 退出登录 |
| `zhihu status` | 查看本地登录状态 |
| `zhihu whoami` | 查看当前用户信息 |

### 内容浏览

| 命令 | 说明 |
|------|------|
| `zhihu hot [--limit N] [--answers N]` | 知乎热榜 |
| `zhihu feed [--limit N]` | 推荐流（摘要） |
| `zhihu feeds [--limit N] [--comment-limit N]` | 推荐流（含全文和评论） |
| `zhihu search <关键词> [--type general\|people\|topic]` | 搜索 |
| `zhihu question <id>` | 问题详情 |
| `zhihu answers <id> [--sort default\|created]` | 问题答案列表 |
| `zhihu answer <id> [--comments]` | 答案详情（可含评论） |
| `zhihu topic <id>` | 话题详情与热门问题 |

### 用户

| 命令 | 说明 |
|------|------|
| `zhihu user <url_token>` | 用户主页 |
| `zhihu user-answers <url_token>` | 用户答案 |
| `zhihu user-articles <url_token>` | 用户文章 |
| `zhihu followers <url_token>` | 粉丝列表 |
| `zhihu following <url_token>` | 关注列表 |

### 互动

| 命令 | 说明 |
|------|------|
| `zhihu vote <answer_id>` | 点赞答案 |
| `zhihu vote <answer_id> --neutral` | 取消点赞 |
| `zhihu follow-question <id>` | 关注问题 |
| `zhihu follow-user <url_token>` | 关注用户 |
| `zhihu ask <标题> [-d 详情] [-t 话题ID]` | 提问 |
| `zhihu pin <标题> [-c 内容] [-i 图片]` | 发想法 |
| `zhihu article <标题> <正文>` | 发专栏文章 |
| `zhihu delete-question <id> [-y]` | 删除问题 |
| `zhihu delete-pin <id> [-y]` | 删除想法 |
| `zhihu delete-article <id> [-y]` | 删除文章 |
| `zhihu collections` | 我的收藏夹 |
| `zhihu notifications` | 通知列表 |

### 通用选项

所有命令均支持 `--json` 输出原始 JSON，方便脚本处理或 AI Agent 消费。

```bash
zhihu hot --json | jq '.[0]'
zhihu answers 12345678 --json | jq '.[].author.name'
```

## 配置

Cookie 保存在 `~/.zhihu-cli/cookies.json`（权限 0600）。

登录二维码图片保存在 `~/.zhihu-cli/login_qrcode.png`（供 AI Agent 视觉模型读取）。

## 开发

```bash
make test     # 运行测试
make lint     # go vet + staticcheck
make cross    # 交叉编译 Linux/macOS/Windows
make tidy     # go mod tidy
```

## 项目结构

```
cmd/zhihu/
  main.go                  # 入口
  commands/                # 命令实现（auth/content/user/interact）
internal/
  auth/                    # QR 登录、Cookie 管理
  client/                  # HTTP 客户端（content/user/interact 分文件）
  config/                  # URL 常量、浏览器指纹、路径
  display/                 # lipgloss 终端渲染
  model/                   # 数据结构
  paginate/                # 泛型分页迭代器
```

## License

Apache 2.0

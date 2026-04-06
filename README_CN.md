[English](README.md) | [中文](README_CN.md)

# wpane

跨平台窗格管理与 AI Agent 跨窗格通信工具，基于 [WezTerm](https://wezfurlong.org/wezterm/) 构建。

> **本项目 100% 由 Claude 开发。** 从架构设计到每一行代码，全部由 Claude Code 完成。你可以 fork 这个仓库，让你自己的 Claude 在此基础上继续开发；也可以把 [SKILL.md](SKILL.md) 交给 Claude，让它从零开始按照你的需求重新实现。

- **给你用** — 在命令行中拆分、聚焦、关闭和标记窗格
- **给 Agent 用** — `wpane` 让任何 Agent 都能读取、输入和发送按键到任意窗格
- **Agent 之间通信** — Claude Code 可以在相邻窗格中向 Codex 发消息，Codex 也能回复。任何能运行命令的 Agent 都可以参与

```powershell
wpane read codex 20              # 读取窗格内容
wpane type codex "review src/auth.ts"  # 向窗格输入文字
wpane read codex 20              # 确认文字已输入
wpane keys codex Enter           # 按回车
```

## 安装

### 前置条件

- 安装并运行 [WezTerm](https://wezfurlong.org/wezterm/install/windows.html)
- [Go](https://go.dev/dl/) 1.21+（用于从源码构建）

### 从源码构建

```bash
git clone https://github.com/huing7373/wpane.git
cd wpane
go build -o wpane .
```

将输出目录添加到 PATH，或将二进制文件移动到已在 PATH 中的目录。

### 交叉编译

```bash
GOOS=windows GOARCH=amd64 go build -o wpane.exe .
GOOS=darwin  GOARCH=arm64 go build -o wpane .
GOOS=linux   GOARCH=amd64 go build -o wpane .
```

## 快速开始

1. 打开 WezTerm
2. 运行 `wpane doctor` 检查环境
3. 运行 `wpane split` 创建新窗格
4. 给它命名：`wpane name 1 worker`
5. 开始交互：

```powershell
wpane read worker 20
wpane type worker "echo hello world"
wpane read worker 20
wpane keys worker Enter
```

## 命令

### 通信

| 命令 | 说明 |
|---|---|
| `wpane read <target> [lines]` | 读取窗格输出（默认 50 行） |
| `wpane type <target> <text>` | 向窗格输入文字（不按回车） |
| `wpane keys <target> <key>...` | 发送特殊按键（Enter、Escape、C-c 等） |

### 管理

| 命令 | 说明 |
|---|---|
| `wpane list` | 列出所有窗格（ID、标签、大小、标题、工作目录） |
| `wpane split [--horizontal] [--name <label>]` | 拆分当前窗格，可选命名，输出新窗格 ID |
| `wpane focus <target>` | 聚焦窗格 |
| `wpane close <target>` | 关闭窗格 |

### 标识

| 命令 | 说明 |
|---|---|
| `wpane name <target> <label>` | 给窗格命名 |
| `wpane find <label>` | 根据标签查找窗格 ID |
| `wpane id` | 输出当前窗格 ID |

### 其他

| 命令 | 说明 |
|---|---|
| `wpane doctor` | 检查环境 |
| `wpane version` | 输出版本号 |
| `wpane help` | 显示帮助 |

## 目标解析

目标可以是：
- **数字** — WezTerm 窗格 ID（如 `0`、`3`），直接使用
- **标签** — 通过 `wpane name` 设置的字符串，自动解析

```powershell
wpane name 3 codex       # 将窗格 3 命名为 "codex"
wpane read codex 20      # 之后就可以用标签代替 ID
```

## 读取守卫

wpane 强制执行**先读后写**的安全协议。在读取窗格之前，不能向其输入或发送按键。每次写入操作后守卫会被清除，需要再次读取才能进行下一次交互。

```
$ wpane type 1 "hello"
error: must read the pane before interacting. Run: wpane read 1
```

这可以防止 Agent 在不了解窗格当前状态的情况下盲目发送输入。

### 读-写-读 循环

每次交互都遵循以下模式：

```powershell
wpane read codex 20                    # 1. 读取 — 满足守卫条件
wpane type codex "review src/auth.ts"  # 2. 输入 — 完成后守卫被清除
wpane read codex 20                    # 3. 读取 — 再次满足守卫条件
wpane keys codex Enter                 # 4. 按键 — 提交
```

## 可用按键

| 按键 | 说明 |
|---|---|
| `Enter` | 回车/提交 |
| `Tab` | Tab 键 |
| `Escape` | Escape 键 |
| `Space` | 空格 |
| `Backspace` | 退格 |
| `Delete` | 删除 |
| `Up` `Down` `Left` `Right` | 方向键 |
| `C-a` 到 `C-z` | Ctrl 组合键（如 `C-c` 表示 Ctrl+C） |

不在列表中的内容会作为文本原样发送。

## Agent 间工作流

```powershell
# 1. 给自己命名
wpane name $(wpane id) claude

# 2. 发现其他窗格
wpane list

# 3. 向另一个 Agent 发消息（读-写-读）
wpane read codex 20
wpane type codex "请检查 src/auth.ts 的改动"
wpane read codex 20
wpane keys codex Enter
```

## 架构

wpane 是 `wezterm cli` 的轻量封装。每个命令映射到一个或几个 WezTerm CLI 调用，外加两个自管理的系统：

- **标签** — 窗格名称到 ID 的映射，存储在 `~/.wpane/labels.json`
- **读取守卫** — 安全状态通过 `~/.wpane/guards/` 中的文件追踪

不直接与 WezTerm 内部通信，所有交互都通过公开的 `wezterm cli` 接口。

## 系统要求

- [WezTerm](https://wezfurlong.org/wezterm/)（任意较新版本）
- Windows、macOS 或 Linux

## 许可证

MIT

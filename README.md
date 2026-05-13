# Memobird CLI

咕咕机跨平台命令行工具，用于连接咕咕机云打印服务。

[![GitHub](https://img.shields.io/badge/GitHub-woodcoal%2Fmemobird-blue?logo=github)](https://github.com/woodcoal/memobird)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://golang.org/)

## 功能特性

- 登录咕咕机账户并缓存凭证
- 查看当前登录状态和设备列表
- 打印文本到咕咕机
- 支持 Markdown 转 HTML 打印（包括表格、代码块等）
- 支持二维码打印
- 支持图片打印
- 支持多设备管理
- 支持配置管理（双次打印间隔等）
- 跨平台支持：Windows、macOS、Linux（AMD64 / ARM64）

## 安装

### 预编译二进制文件

从 [Releases](https://github.com/woodcoal/memobird/releases) 页面下载对应平台的二进制文件。

### 从源码编译

```bash
git clone https://github.com/woodcoal/memobird.git
cd memobird
go build .
```

### 跨平台编译

```bash
# Linux/macOS
./build.sh

# Windows PowerShell
.\build.ps1
```

## 使用方法

### 首次使用 - 登录

```bash
memobird login -u 手机号 -p 密码
```

### 查看状态

```bash
memobird status
```

### 打印文本

```bash
# 普通文本（支持 Markdown 语法）
memobird print "内容"

# 禁止 markdown 转换，直接打印纯文本
memobird print --no-markdown "纯文本"
```

### 打印二维码

```bash
memobird print -q "内容"
```

### 打印图片

```bash
memobird print --img "图片URL"
```

### 指定设备

```bash
memobird print -i 0 "内容"
```

### 配置管理

```bash
# 显示所有配置
memobird config

# 查看双次打印间隔
memobird config doubleinterval

# 设置双次打印间隔为120秒
memobird config doubleinterval 120
```

## 命令说明

| 命令 | 说明 | 示例 |
|------|------|------|
| `login` | 登录咕咕机账户 | `memobird login -u 手机号 -p 密码` |
| `status` | 查看登录状态和设备列表 | `memobird status` |
| `print` | 打印文本到咕咕机 | `memobird print "内容"` |
| `config` | 查看或修改配置 | `memobird config doubleinterval 120` |

### print 命令选项

| 选项 | 简写 | 说明 |
|------|------|------|
| `--index` | `-i` | 设备索引号（默认 0） |
| `--qr` | `-q` | 将内容转换为二维码打印 |
| `--img` | | 使用图片 URL 打印 |
| `--force` | `-f` | 强制刷新用户信息和设备列表 |
| `--no-markdown` | | 禁止 markdown 转换，直接打印纯文本 |
| `--user` | `-u` | 用户名（手机号），直接登录模式 |
| `--password` | `-p` | 密码，直接登录模式 |

## 配置文件

配置文件位于 `~/.memobird/config.json`，包含：

- `cookies`: 登录凭证
- `userInfo`: 用户信息和设备列表
- `lastPrintAt`: 上次打印时间戳
- `doubleInterval`: 双次打印间隔（秒）

## 注意事项

1. 第一次使用需要先登录
2. 打印时会自动判断是否需要提交两次（咕咕机接口特性）
3. 纯文本会自动尝试转换为 HTML 格式打印（支持 Markdown 语法）
4. 使用 `--no-markdown` 可以禁止 markdown 转换，直接打印纯文本
5. 双次打印间隔可通过 `memobird config doubleinterval` 配置

## 技术栈

- [Go](https://golang.org/) 1.21+
- [Cobra](https://github.com/spf13/cobra) - CLI 框架
- [gomarkdown](https://github.com/gomarkdown/markdown) - Markdown 转 HTML

## 项目结构

```
memobird/
├── main.go              # 入口文件
├── cmd/                 # 命令定义
│   ├── root.go          # 根命令
│   ├── login.go         # 登录命令
│   ├── print.go         # 打印命令
│   ├── status.go        # 状态命令
│   ├── config.go        # 配置命令
│   └── internal/        # 内部实现
│       └── api.go       # API 接口实现
├── cli/                 # 预编译二进制文件
├── skill/               # Claude Code Skill
│   ├── SKILL.md
│   └── _meta.json
├── build.sh             # Linux/macOS 编译脚本
├── build.ps1            # Windows 编译脚本
├── go.mod
├── go.sum
├── README.md
└── LICENSE
```

## 开源协议

本项目采用 [MIT License](LICENSE) 开源协议。

## 作者

- **木炭** (woodcoal)
- GitHub: [@woodcoal](https://github.com/woodcoal)

## 相关链接

- [GitHub 仓库](https://github.com/woodcoal/memobird)
- [问题反馈](https://github.com/woodcoal/memobird/issues)
- [咕咕机官网](https://www.memobird.cn/)

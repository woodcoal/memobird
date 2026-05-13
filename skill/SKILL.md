# memobird skill

咕咕机云打印服务的 Claude Code skill，用于管理咕咕机设备的打印任务。

## 功能

- 登录咕咕机账户并缓存凭证
- 查看当前登录状态和设备列表
- 打印文本到咕咕机
- 支持 Markdown 转 HTML 打印
- 支持二维码打印
- 支持图片打印
- 支持配置管理（双次打印间隔等）

## 触发短语

- "打印到咕咕机"
- "咕咕机打印"
- "memobird 打印"
- "打印二维码"
- "打印图片"
- "查看咕咕机状态"
- "咕咕机登录"

## 使用方法

### 首次使用 - 登录

用户说 "我要打印" 或 "使用咕咕机" 时，引导用户执行登录：

```bash
memobird login -u [手机号] -p [密码]
```

### 查看状态

用户说 "查看咕咕机状态" 或 "我的设备列表" 时，执行：

```bash
memobird status
```

### 打印普通文本

用户说 "打印 XXX" 或 "把 XXX 打印出来" 时，执行：

```bash
memobird print "XXX"
```

### 打印二维码

用户说 "打印二维码 XXX" 时，执行：

```bash
memobird print -q "XXX"
```

### 打印图片

用户说 "打印图片 XXX" 时，执行：

```bash
memobird print --img "XXX"
```

### 指定设备

用户说 "打印到设备X" 时，执行：

```bash
memobird print -i [设备索引] "内容"
```

### 配置管理

用户说 "查看配置" 或 "修改配置" 时，执行：

```bash
# 查看所有配置
memobird config

# 查看双次打印间隔
memobird config doubleinterval

# 设置双次打印间隔为120秒
memobird config doubleinterval 120
```

## 命令行说明

### 登录命令

```bash
memobird login -u 手机号 -p 密码
```

### 状态命令

```bash
memobird status
# 输出示例：
# 用户: xxx
# 设备列表:
# [0] print_1
# [1] print_2
```

### 打印命令

```bash
# 普通文本（支持 Markdown 语法）
memobird print "内容"

# 二维码打印
memobird print -q "内容"

# 图片打印
memobird print --img "图片URL"

# 指定设备索引
memobird print -i 0 "内容"

# 强制刷新配置
memobird print -f "内容"

# 禁止 markdown 转换
memobird print --no-markdown "纯文本"

# 直接登录并打印（不缓存）
memobird print -u 手机号 -p 密码 "内容"
```

### 配置命令

```bash
# 显示所有配置
memobird config

# 查看单个配置项
memobird config doubleinterval

# 修改配置项
memobird config doubleinterval 120
```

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

## 项目信息

- **仓库地址**: https://github.com/woodcoal/memobird
- **许可证**: MIT License
- **作者**: 木炭 (woodcoal)

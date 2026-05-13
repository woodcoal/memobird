# 更新日志

所有 notable 更改都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
并且本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [1.0.0] - 2025-04-23

### 新增

- 咕咕机 CLI 工具初始版本
- 支持登录咕咕机账户并缓存凭证
- 支持查看登录状态和设备列表
- 支持打印文本到咕咕机
- 支持 Markdown 转 HTML 打印（包括表格、代码块等）
- 支持二维码打印
- 支持图片打印
- 支持多设备管理
- 支持配置管理（双次打印间隔等）
- 跨平台支持：Windows、macOS、Linux（AMD64 / ARM64）
- Claude Code Skill 支持

### 技术栈

- Go 1.21+
- Cobra CLI 框架
- gomarkdown Markdown 解析库

## [0.1.0] - 2025-04-21

### 新增

- 项目初始化和基础架构搭建
- 咕咕机 API 接口封装
- 基础打印功能实现

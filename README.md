# 三角洲反作弊环境监测工具

基于 **Go + Wails v2 + Vue 3** 构建的桌面应用，用于检测 PC 环境中可能触发反作弊系统的风险因素。

## 功能概览

### 检测项目（4大类）

| 类别 | 检测内容 |
|------|----------|
| **CPU 虚拟化** | VT-x / AMD-V 硬件支持、BIOS/UEFI 虚拟化开关 |
| **VT-d / IOMMU** | ACPI DMAR 表、内核 DMA 保护 |
| **内核隔离** | 基于虚拟化的安全（VBS）、内存完整性（HVCI）、System Guard |
| **Hyper-V** | 安装状态、vmms 服务、hypervisorlaunchtype 启动类型 |

### UI 特性

- 现代化深色主题界面
- 实时安全评分（环形进度条）
- 分类筛选标签（全部/危险/警告/通过/信息）
- 检测结果动画展示
- 系统信息面板（CPU/内存/GPU等）

## 环境要求

### 开发环境

1. **Go** 1.21+
2. **Node.js** 18+
3. **Wails CLI** v2.9+
4. Windows 10/11（需要 Windows API）

### 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

## 快速开始

### 1. 安装前端依赖

```bash
cd frontend
npm install
cd ..
```

### 2. 一键运行

| 方式 | 作用 | 等价命令 |
|------|------|----------|
| 双击 `run.bat` | 用当前 `frontend/dist` 直接启动 | `go run -tags production .` |
| 双击 `dev.bat` | 开发模式，前端改动实时生效 | `wails dev` |
| 终端执行 `go run ./cmd/run` | 纯 Go 单命令启动，无需 bat | 内部调用 `go run -tags production .` |
| VS Code 按 `F5` | 调试启动，自动带标签（需安装 Go 插件） | 见 `.vscode/launch.json` |
| VS Code 按 `Ctrl+Shift+B` | 直接运行，不依赖任何插件 | 见 `.vscode/tasks.json` |

> 裸 `go run .` 不可用：Wails 必须带 `dev` 或 `production` 构建标签，否则会走空实现并立即退出。
> 不建议用 Code Runner 插件跑 bat：它不认识 Wails 的构建标签，且对 bat 的执行包装容易出错。用 VS Code 原生任务/调试配置即可。

### 3. 开发模式运行

```bash
wails dev
```

### 4. 构建可执行文件

```bash
wails build
```

构建产物在 `build/bin/` 目录下。

## 项目结构

```
Delta_Force_Check/
├── main.go              # Wails 应用入口
├── app.go               # 后端检测逻辑（所有检测项）
├── go.mod               # Go 依赖
├── wails.json           # Wails 配置
├── frontend/            # Vue 3 前端
│   ├── index.html
│   ├── package.json
│   ├── vite.config.js
│   └── src/
│       ├── main.js
│       ├── App.vue      # 主界面组件
│       ├── styles/
│       │   └── app.css  # 全局样式
│       └── wailsjs/     # Go 绑定声明
│           └── go/
│               ├── main/
│               │   ├── App.js
│               │   └── App.d.ts
│               └── models.ts
└── build/               # 构建产物（自动生成）
```

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.21、golang.org/x/sys/windows |
| 框架 | Wails v2.9 |
| 前端 | Vue 3、Vite 5 |
| Windows API | kernel32.dll、注册表、WMI / PowerShell |

## 声明

本工具**仅用于环境检测**，不修改任何游戏文件、不注入任何进程、不绕过任何反作弊系统。所有检测操作均为只读检查。

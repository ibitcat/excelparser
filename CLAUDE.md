# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

基于 Go 的 Excel 配置表解析器，用于游戏开发。支持将 `.xlsx` 文件转换为 Lua、JSON 或 C#（MessagePack）格式，并提供两种运行模式：

- **GUI 模式**（默认）：基于 [Viva](https://github.com/vivaui/viva) 的纯 Go 原生 GPU 桌面应用（无 WebView，无需前端构建）
- **CLI 模式**（build tag `cli`）：纯命令行工具

## 构建与运行

### 依赖工具

- Go 1.26+

### 常用命令

```bash
# 运行 GUI 版本
go run .

# 构建 GUI 版本（Windows，隐藏控制台窗口）
go build -trimpath -ldflags "-w -s -H windowsgui" -o bin/excelparser.exe .

# 构建 CLI 版本
go build -tags cli -trimpath -ldflags "-w -s" -o bin/excelparser_cli.exe .

# 运行全部测试（含 Viva 无头 UI 测试与属性检查）
go test -tags vivadev ./... -count=1

# 运行 CLI
./bin/excelparser_cli --path=./xlsx --server=lua --client=json --indent --force
```

### CLI 参数

| 参数        | 说明                                                 |
| ----------- | ---------------------------------------------------- |
| `--path`    | xlsx 配置文件目录                                    |
| `--output`  | 输出目录（默认 `.`）                                 |
| `--server`  | 服务端格式，如 `--server=lua` 或 `--server=lua,json` |
| `--client`  | 客户端格式，如 `--client=json`                       |
| `--indent`  | JSON 美化输出                                        |
| `--force`   | 强制重新导出所有文件                                 |
| `--compact` | 紧凑模式（减少文件大小）                             |
| `--i18n`    | 国际化翻译路径                                       |
| `--lang`    | 目标语言（如 `en_US`）                               |

输出路径格式：`{output}/{server|client}/{format}/`

## 核心架构

### 数据流

1. `main.go`（GUI）或 `main_cli.go`（CLI）→ 调用 `core.Run()`
2. `core.Run()` → `WalkPath()` 扫描 xlsx 目录 → 构建 `XlsxList`
3. ants 协程池（10 goroutine）并发处理每个文件
4. 每个文件：`parseExcel` → `parseHeader` → `checkFields` → `checkRows` → `formatRows` → `writeToFile`
5. `export.yaml` 缓存上次导出时间，跳过未修改文件

### 关键组件

- **[core/xlsx.go](core/xlsx.go)**：`Xlsx` 核心结构体，持有文件句柄和解析状态；`parseField` 递归解析嵌套类型
- **[core/field.go](core/field.go)**：`Field` 递归字段树，表示 array/map/struct 嵌套
- **[core/type.go](core/type.go)**：类型系统，10 种基础类型 + 复合类型；`checkJsonVal` 递归验证 JSON 结构
- **[core/formater.go](core/formater.go)**：`iFormater` 策略接口，由 `LuaFormater` 和 `JsonFormater` 实现
- **[core/defines.go](core/defines.go)**：全局标志 `GFlags`、常量定义
- **[service/service.go](service/service.go)**：纯 Go 业务服务层，负责 `.excelparser.json` 读写、文件扫描、打开文件/目录与导出事件调度
- **[gui/](gui/)**：基于 `vivaui/viva` 的原生桌面界面（`theme.go`、`model.go`、`config_section.go`、`options_bar.go`、`file_table.go`、`status_bar.go`、`app.go`）
- **[assets/](assets/)**：嵌入应用窗口图标

### GUI 架构（Viva）

- `main.go`（`//go:build !cli`）调用 `gui.Run()` 启动原生窗口（Direct3D 11 / Metal / Vulkan）
- 页面状态统一由窗口线程上的 `gui.Model` 管理，窗口空闲时零轮询
- 后台 `core.Run` 进度事件通过 `app.Delivery.Post` 安全投递回窗口线程更新表格状态胶囊与多错误 `HoverCard`
- 配置持久化到 `.excelparser.json`（工作目录，300ms 防抖写入）
- 通过 `gui/gui_test.go` 使用 Viva `app.Driver` 与 `headless.CheckLayout` 执行无头自动化测试

## Excel 表头格式

每个 Excel 文件使用固定 **4 行表头**：

```
Row 1 (NameLine):  字段名
Row 2 (TypeLine):  字段类型
Row 3 (ModeLine):  导出模式 s=server, c=client, x=不导出, 空=both
Row 4 (DescLine):  字段描述
```

### Sheet 命名

- `data`：横向表（多行数据，第一列为 ID）
- `vdata`：纵向表（单行全局配置）

### 类型系统

- 基础类型：`int`、`uint`、`float`、`bool`、`string`、`json`、`i18n`
- 定长数组：`[3]int`，二维：`[2][3]int`
- Map：`map[int]string`，嵌套：`map[int]map[int]string`
- 结构体：`struct<TypeName>`（具名）或 `struct`（匿名）
- JSON 动态类型：`json:[]int`（尖括号内描述真实结构）

### 文件命名

`道具@item.xlsx` → 输出为 `item.lua` / `item.json`（`@` 前为显示名，后为导出文件名）

## 关键实现细节

### 字段解析（[core/xlsx.go](core/xlsx.go)）

`parseField` 使用合并单元格（`getMergeRangeX`）推断嵌套结构：

- 合并单元格跨度决定数组容量
- Map 的 key/value 按列对出现
- Struct 子字段用点号分隔（如 `s1.a`、`s1.b`）

### 数据缓存

`Datas []string` 积累输出片段，最终 `strings.Join` 一次性写文件。`appendData`/`replaceComma`/`replaceTail` 操作此缓存。

### 国际化

读取 `.po` 文件（gotext 库）→ 对标记 `I18n=true` 的字段替换值 → 记录引用位置用于 `.po` 更新。

## 扩展指南

### 新增输出格式

1. 在 [core/formater.go](core/formater.go) 实现 `iFormater` 接口
2. 在 `NewFormater` switch 添加 case
3. 在 `writeToFile` 添加文件扩展名映射

### 新增类型

1. 在 [core/type.go](core/type.go) 添加 `const T*` 常量
2. 在 `parseType` 添加解析逻辑
3. 在各 formatter 的 `formatData` 添加处理分支

## 常见陷阱

- **`HeadLineNum=4` 不可改**：整个解析系统依赖此常量
- **字段索引基于合并后的列**：复杂类型占多列，索引需累加
- **纵向表不支持 compact**：`vdata` sheet 的 `FlagCompact` 被忽略
- **错误上限 `MaxErrorCnt=6`**：防止错误日志爆炸
- **goroutine 顺序**：`wg.Wait()` 后才能 `close(FinishChan)`，顺序不能颠倒
- **GUI 与 CLI 互斥**：通过 build tag `cli` 区分，两者共享 `core` 包但入口不同

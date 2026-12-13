# iurx

Alpine apk 镜像源切换工具。

`iurx` 用于列出、切换、恢复 Alpine 的 `apk` 镜像源，支持预设镜像源与自定义源。
在切换前会自动备份原始 `repositories` 文件，切换成功后执行 `apk update`。

- 语言：Go（单 `main` 包）
- 平台：Alpine / Linux
- 二进制回退名：`iurx`

---

## 功能

- **列出预设源** —— 显示支持的预设镜像源
  （`aliyun qinghua ustc huawei tencent alpine`）
- **查看当前源** —— 打印当前 `/etc/apk/repositories` 内容
- **使用预设源** —— 通过名称切换到预设镜像源
- **使用自定义源** —— 切换到任意自定义镜像地址（支持多行）
- **恢复默认源** —— 从备份恢复；若备份不存在则回退官方 Alpine 源
- **自动备份** —— 任何写入前先将原 `repositories` 备份到
  `/etc/apk/repositories.backup`
- **自动 `apk update`** —— 写入成功后执行 `apk update`
- **全面支持 dry-run** —— 预览文件内容与命令，不写入、不执行

---

## 安装

```bash
# 从源码构建
go build -o iurx .

# 或安装到 $GOBIN / $GOPATH/bin
go install .
```

工具需在 Alpine（或兼容环境）中运行，依赖 `apk` 命令。它会读取
`/etc/alpine-release` 检测 Alpine 版本，并取前两段（如 `3.20`）。

> **注意：** 写入 `/etc/apk/repositories` 与执行 `apk update` 通常需要
> root 权限，请按需使用 `sudo`（或以 root 运行）。

---

## 用法

```
iurx --cmd <命令> [选项]
iurx help <命令>
```

### 命令

| 命令 | 说明 |
|---|---|
| `repo/list` | 列出支持的预设镜像源 |
| `repo/current` | 显示当前镜像源 |
| `repo/use` | 使用预设镜像源（`--name`） |
| `repo/set` | 使用自定义镜像源（`--url`） |
| `repo/restore` | 从备份恢复默认源 |

### 共用参数

| 参数 | 说明 | 默认值 |
|---|---|---|
| `-c, --cmd <命令>` | 要执行的命令 | `repo/list` |
| `--name <name>` | 预设源名（`repo/use` 使用） | — |
| `--url <url>` | 自定义源地址（`repo/set` 使用，支持多行） | — |
| `--dry-run` | 仅预览，不写入、不执行 | `false` |
| `-h, --help` | 显示帮助 | — |
| `-v, --version` | 显示版本 | — |
| `--author` | 显示作者 | — |

### 预设镜像源名称

`aliyun` · `qinghua` · `ustc` · `huawei` · `tencent` · `alpine`

每个预设会按检测到的 Alpine 版本生成两行（`main` 与 `community`），例如：

```
https://mirrors.aliyun.com/alpine/v3.20/main
https://mirrors.aliyun.com/alpine/v3.20/community
```

---

## 示例

### 列出预设源

```bash
iurx --cmd repo/list
```

### 查看当前镜像源

```bash
iurx --cmd repo/current
```

### 使用预设镜像源

```bash
# 使用清华源
iurx --cmd repo/use --name qinghua

# 仅预览
iurx --cmd repo/use --name aliyun --dry-run
```

### 使用自定义镜像源

```bash
# 单行
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main"

# 多行
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main
https://example.com/alpine/v3.20/community"

# 仅预览
iurx --cmd repo/set --url "https://example.com/alpine/v3.20/main" --dry-run
```

### 恢复默认镜像源

```bash
# 从 /etc/apk/repositories.backup 恢复（或回退官方源）
iurx --cmd repo/restore

# 仅预览
iurx --cmd repo/restore --dry-run
```

### 帮助与版本

```bash
# 总帮助
iurx help

# 命令级帮助
iurx help repo/use

# 版本
iurx --version

# 作者
iurx --author
```

---

## 行为细节

### 备份

写入 `/etc/apk/repositories` 之前，工具会检查
`/etc/apk/repositories.backup`：

- 若**不存在**，则将当前 `/etc/apk/repositories` 复制为备份文件。
- 若**已存在**，则保持不动（因此备份始终反映最初状态）。

等价于：

```sh
[ ! -f "$BACKUP_FILE" ] && cp /etc/apk/repositories "$BACKUP_FILE"
```

### 恢复

- 若 `/etc/apk/repositories.backup` 存在，则将其复制回
  `/etc/apk/repositories`。
- 若**不存在**，则回退为官方 Alpine 源
  （`https://dl-cdn.alpinelinux.org/alpine/v<ver>/main` 与 `/community`）。

### `apk update`

在 `repo/use`、`repo/set`、`repo/restore` 成功写入后，工具会执行：

```bash
apk update
```

在 `--dry-run` 模式下，**不会**写入、**不会**创建备份、**不会**执行
`apk update`，仅打印目标路径与内容供预览。

---

## Alpine 版本检测

工具读取 `/etc/alpine-release` 并取前两段，等价于：

```sh
ALPINE_VERSION=$(cat /etc/alpine-release | cut -d. -f1,2)
```

若文件无法读取，回退为 `3.20`。

---

## 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 成功 |
| `1` | 参数非法（如缺少 `--name` / `--url`，或未知预设源名） |

注意：单条命令失败（例如权限不足导致 `apk update` 失败）会就地打印，
但不一定中断整体流程。

---

## 版本

`v2026.12.13`

## 作者

ymc-github <yemiancheng1993@163.com> (https://github.com/ymc-github)

---

## 说明

- 面向 Alpine / Linux。写入 `/etc/apk/repositories` 与执行 `apk update`
  通常需要 root 权限。
- `--dry-run` 会打印目标路径与内容，但**不会**写入文件、**不会**创建备份、
  **不会**执行 `apk update`。
- 内置 UTF-16 输出解码以兼容 Windows 风格工具；Alpine 上的 `apk` 通常输出
  UTF-8。
# pwm

`pwm` 是一个本地优先的终端密码管理工具。它使用主密码加密本机密码库，并提供键盘友好的 TUI 来管理、搜索和复制账号密码。

数据默认保存在本机；如果需要跨设备使用，可以通过 WebDAV 同步加密后的密码库文件。

## 特性

- 本地加密密码库，默认路径为 `~/.config/pwm/pwm.dat`
- Argon2id 密钥派生与 AES-256-GCM 加密
- 终端 TUI，支持添加、编辑、删除、搜索和复制
- 删除记录需要二次确认，降低误删风险
- CSV 导入/导出，便于备份和迁移
- WebDAV 手动同步，适用于 AList、Nextcloud、坚果云等服务
- 原子写入密码库，覆盖前自动保留 `pwm.dat.bak`

## 安装

### 使用 Go 安装

需要 Go 1.25 或更新版本。

```bash
go install github.com/kiry163/pwm@latest
```

请确认 `$GOPATH/bin` 或 `$HOME/go/bin` 已加入 `PATH`。

### 下载预编译二进制

可以从 GitHub Releases 下载对应平台的压缩包。发布版本提供以下目标：

- macOS amd64 / arm64
- Linux amd64 / arm64
- Windows amd64 / arm64

### 从源码构建

```bash
git clone https://github.com/kiry163/pwm.git
cd pwm
go build -o pwm
```

## 快速开始

启动 TUI：

```bash
pwm
```

首次运行时输入一个主密码，`pwm` 会创建新的加密密码库。后续启动时使用同一个主密码解锁。

查看版本：

```bash
pwm version
```

如果忘记主密码，密码库无法恢复。

## TUI 快捷键

| 按键 | 操作 |
| :-- | :-- |
| `j` / `down` | 向下移动 |
| `k` / `up` | 向上移动 |
| `/` | 搜索站点、用户名或备注 |
| `enter` | 编辑选中记录 |
| `a` | 添加记录 |
| `d`，再按一次 `d` | 删除选中记录 |
| `c` | 复制密码 |
| `u` | 复制用户名 |
| `b` | 复制用户名和密码 |
| `?` | 切换帮助信息 |
| `ctrl+c` | 退出 |

编辑器快捷键：

| 按键 | 操作 |
| :-- | :-- |
| `tab` / `shift+tab` | 在字段之间切换 |
| 在最后一个字段按 `enter` | 保存 |
| `esc` | 取消 |

## 导入与导出

导出为明文 CSV：

```bash
pwm export -o pwm_backup.csv
```

导出到标准输出：

```bash
pwm export
```

从 CSV 导入：

```bash
pwm import -f pwm_backup.csv
```

导出的 CSV 文件包含明文密码。导出到文件时，`pwm` 会把文件权限设置为 `0600`，但仍应妥善保存或及时删除该文件。

CSV 表头必须严格匹配：

```csv
site_name,url,username,password,note,created_at
```

必填字段：

- `site_name`
- `username`
- `password`

`created_at` 是可选字段。如果填写，必须使用 RFC3339 格式，例如 `2026-01-01T12:00:00Z`。

## WebDAV 同步

`pwm` 通过 WebDAV 同步加密后的 `pwm.dat`。同步过程不会上传主密码或明文记录。

配置文件路径：

```text
~/.config/pwm/config.toml
```

示例配置：

```toml
[sync]
provider = "webdav"
remote_path = "/pwm/pwm.dat"

[sync.webdav]
url = "https://alist.example.com/dav/"
username = "pwm"
password = "alist-app-password"
```

建议创建专用 WebDAV 用户，只授权访问用于同步的目录。

同步命令：

```bash
pwm sync
pwm sync status
pwm sync pull
pwm sync push
```

说明：

- `pwm sync`：自动判断本地和远端变化，日常同步优先使用这个命令。
- `pwm sync status`：查看本地密码库、远端文件和上次同步状态的差异。
- `pwm sync push`：上传本地 `~/.config/pwm/pwm.dat`。
- `pwm sync pull`：下载远端密码库并覆盖本地文件，覆盖前会备份为 `pwm.dat.bak`。

同步状态保存在：

```text
~/.config/pwm/sync-state.json
```

如果是第一次同步且本地和远端都已有密码库，`pwm sync` 会要求使用 `pwm sync pull` 或 `pwm sync push` 明确选择同步方向。如果检测到本地和远端都发生变化，`pwm sync`、`pull` 和 `push` 都会拒绝覆盖。当前版本不做自动合并。

## 安全说明

- 主密码不会写入磁盘。
- 密码库文件只保存随机 salt 和加密后的记录数据。
- AES-GCM 会校验数据完整性，主密码错误或密文损坏时无法解密。
- 密码库保存使用临时文件和原子替换，覆盖前保留 `pwm.dat.bak`。
- WebDAV 同步只传输加密后的 `pwm.dat`。
- 剪贴板内容由系统剪贴板管理，`pwm` 不会自动清空剪贴板。

## 开发

运行测试：

```bash
go test ./...
```

运行 vet：

```bash
go vet ./...
```

格式化代码：

```bash
gofmt -w main.go cmd/*.go internal/*/*.go
```

## 许可证

本项目基于 MIT License 开源，详见 [LICENSE](LICENSE)。

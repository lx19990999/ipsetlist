# IPSetList - 跨平台IP切换工具

一个基于Go和Fyne框架的跨平台网络IP配置管理工具。

## 功能特性

- 🖥️ 跨平台支持：Windows、Linux、macOS
- 🔄 网络接口管理：查看和管理系统网络接口
- 📱 静态IP配置：手动设置固定IP地址
- 🌐 DHCP配置：自动获取IP地址
- 💾 配置方案保存：保存多个IP配置方案
- 📂 配置文件管理：配置文件位于 `~/.config/ipsetlist/config.json`

## 安装依赖

```bash
go mod download
```

## 构建

### Windows
```bash
GOOS=windows GOARCH=amd64 go build -o ipsetlist.exe
```

### Linux
```bash
GOOS=linux GOARCH=amd64 go build -o ipsetlist
```

### macOS
```bash
GOOS=darwin GOARCH=amd64 go build -o ipsetlist-mac
```

### 跨平台构建（推荐）
```bash
# 构建所有平台
make build-all
```

## 运行

```bash
go run main.go
```

或者构建后运行：

```bash
# Linux/macOS
./ipsetlist

# Windows
ipsetlist.exe
```

## 使用说明

1. **选择网络接口**：从下拉列表选择要配置的网络接口
2. **选择配置类型**：选择静态IP或DHCP
3. **配置IP地址**：如果是静态IP，填写IP地址、子网掩码、网关和DNS
4. **保存方案**：点击"保存方案"将当前配置保存为预设方案
5. **应用设置**：点击"应用设置"将配置应用到选定的网络接口
6. **加载方案**：从方案下拉列表选择已保存的配置方案

## 系统要求

- Go 1.19 或更高版本
- 管理员权限（修改网络设置需要）

### Windows
- 需要管理员权限运行
- 支持Windows 10/11

### Linux
- 需要NetworkManager
- 支持主流Linux发行版（Ubuntu、CentOS、Debian等）

### macOS
- 需要管理员权限
- 支持macOS 10.14+

## 配置文件

配置文件位于：`~/.config/ipsetlist/config.json`

示例配置：
```json
{
  "profiles": [
    {
      "name": "办公室网络",
      "interface": "eth0",
      "type": "static",
      "ip_config": {
        "ip_address": "192.168.1.100",
        "subnet_mask": "255.255.255.0",
        "gateway": "192.168.1.1",
        "dns": "8.8.8.8"
      }
    },
    {
      "name": "家庭网络",
      "interface": "eth0",
      "type": "dhcp"
    }
  ]
}
```

## 注意事项

1. **管理员权限**：修改网络设置需要管理员权限，请以管理员身份运行程序
2. **网络连接**：修改IP设置可能会导致短暂的网络中断
3. **备份配置**：建议备份重要网络配置
4. **兼容性**：不同操作系统的网络管理命令可能有所不同

## 故障排除

### Windows
- 确保以管理员身份运行
- 检查防火墙设置

### Linux
- 确保安装了NetworkManager
- 检查网络接口名称是否正确

### macOS
- 确保有管理员权限
- 检查网络服务是否启用

## 开发

项目结构：
```
ipsetlist/
├── main.go              # 主程序入口
├── config/
│   └── config.go        # 配置文件管理
├── network/
│   └── manager.go       # 网络接口管理
├── go.mod               # Go模块文件
├── go.sum               # Go依赖校验
└── README.md           # 项目文档
```

## 许可证

MIT License
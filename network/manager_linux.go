// +build linux

package network

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
)

// Linux网络管理器实现
type LinuxNetworkManager struct{}

func (l *LinuxNetworkManager) GetInterfaces() ([]InterfaceInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %v", err)
	}

	var result []InterfaceInfo
	for _, iface := range interfaces {
		info := InterfaceInfo{
			Name:       iface.Name,
			MACAddress: iface.HardwareAddr.String(),
			IsUp:       iface.Flags&net.FlagUp != 0,
		}

		// 获取IP地址
		addrs, err := iface.Addrs()
		if err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						info.IPAddress = ipnet.IP.String()
						break
					}
				}
			}
		}

		result = append(result, info)
	}

	return result, nil
}

func (l *LinuxNetworkManager) SetStaticIP(interfaceName string, ip string, subnetMask string, gateway string, dns string) error {
	// 首先检查连接是否存在
	connectionName, err := l.getConnectionName(interfaceName)
	if err != nil {
		return fmt.Errorf("获取连接信息失败: %v", err)
	}

	// 验证IP地址格式
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("无效的IP地址格式: %s", ip)
	}

	// 转换为CIDR格式
	cidr, err := l.subnetMaskToCIDR(subnetMask)
	if err != nil {
		return fmt.Errorf("子网掩码转换失败: %v", err)
	}

	// Linux系统使用nmcli命令（NetworkManager）
	cmd := exec.Command("nmcli", "con", "mod", connectionName, "ipv4.addresses", ip+"/"+cidr)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置IP地址失败: %v", err)
	}

	if gateway != "" {
		if net.ParseIP(gateway) == nil {
			return fmt.Errorf("无效的网关地址格式: %s", gateway)
		}
		cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.gateway", gateway)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置网关失败: %v", err)
		}
	}

	if dns != "" {
		// 验证DNS格式
		dnsServers := strings.Split(dns, ",")
		for _, server := range dnsServers {
			server = strings.TrimSpace(server)
			if net.ParseIP(server) == nil {
				return fmt.Errorf("无效的DNS地址格式: %s", server)
			}
		}
		cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.dns", dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	}

	// 设置为手动模式
	cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.method", "manual")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置手动模式失败: %v", err)
	}

	// 重新激活连接
	cmd = exec.Command("nmcli", "con", "up", connectionName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("激活连接失败: %v", err)
	}

	return nil
}

func (l *LinuxNetworkManager) SetDHCP(interfaceName string) error {
	// 首先检查连接是否存在
	connectionName, err := l.getConnectionName(interfaceName)
	if err != nil {
		return fmt.Errorf("获取连接信息失败: %v", err)
	}

	cmd := exec.Command("nmcli", "con", "mod", connectionName, "ipv4.method", "auto")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 设置DNS为自动（DHCP）
	cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.dns", "")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DNS自动失败: %v", err)
	}

	// 重新激活连接
	cmd = exec.Command("nmcli", "con", "up", connectionName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("激活连接失败: %v", err)
	}

	return nil
}

func (l *LinuxNetworkManager) SetDHCPWithDNS(interfaceName string, dns string) error {
	// 首先检查连接是否存在
	connectionName, err := l.getConnectionName(interfaceName)
	if err != nil {
		return fmt.Errorf("获取连接信息失败: %v", err)
	}

	cmd := exec.Command("nmcli", "con", "mod", connectionName, "ipv4.method", "auto")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 设置静态DNS（在DHCP模式下）
	if dns != "" {
		cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.dns", dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	} else {
		// 如果没有指定DNS，则设置为自动
		cmd = exec.Command("nmcli", "con", "mod", connectionName, "ipv4.dns", "")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS自动失败: %v", err)
		}
	}

	// 重新激活连接
	cmd = exec.Command("nmcli", "con", "up", connectionName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("激活连接失败: %v", err)
	}

	return nil
}

func (l *LinuxNetworkManager) GetCurrentConfig(interfaceName string) (*InterfaceInfo, error) {
	interfaces, err := l.GetInterfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		if iface.Name == interfaceName {
			return &iface, nil
		}
	}

	return nil, fmt.Errorf("未找到接口: %s", interfaceName)
}

// getConnectionName 获取接口对应的NetworkManager连接名称
func (l *LinuxNetworkManager) getConnectionName(interfaceName string) (string, error) {
	// 首先尝试获取连接列表
	cmd := exec.Command("nmcli", "-t", "-f", "NAME,DEVICE", "con", "show")
	output, err := cmd.Output()
	if err != nil {
		// 如果获取连接列表失败，尝试使用接口名作为连接名
		return interfaceName, nil
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		parts := strings.Split(line, ":")
		if len(parts) >= 2 && parts[1] == interfaceName {
			return parts[0], nil // 返回连接名称
		}
	}

	// 如果没有找到对应的连接，可能需要创建新连接或使用接口名
	return interfaceName, nil
}

// subnetMaskToCIDR 将子网掩码转换为CIDR表示法
func (l *LinuxNetworkManager) subnetMaskToCIDR(subnetMask string) (string, error) {
	ip := net.ParseIP(subnetMask)
	if ip == nil {
		return "", fmt.Errorf("无效子网掩码格式: %s", subnetMask)
	}

	// 转换为4字节
	ip = ip.To4()
	if ip == nil {
		return "", fmt.Errorf("只支持IPv4子网掩码")
	}

	// 计算前缀长度
	prefixLen := 0
	for _, b := range ip {
		for i := 7; i >= 0; i-- {
			if b&(1<<i) != 0 {
				prefixLen++
			} else {
				goto done
			}
		}
	}
done:
	return fmt.Sprintf("%d", prefixLen), nil
}
// +build darwin

package network

import (
	"fmt"
	"net"
	"os/exec"
)

// macOS网络管理器实现
type MacOSNetworkManager struct{}

func (m *MacOSNetworkManager) GetInterfaces() ([]InterfaceInfo, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %v", err)
	}

	var result []InterfaceInfo
	for _, iface := range interfaces {
		// 跳过回环接口
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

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

func (m *MacOSNetworkManager) SetStaticIP(interfaceName string, ip string, subnetMask string, gateway string, dns string) error {
	// macOS使用networksetup命令
	cmd := exec.Command("networksetup", "-setmanual", interfaceName, ip, subnetMask, gateway)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置静态IP失败: %v", err)
	}

	if dns != "" {
		cmd = exec.Command("networksetup", "-setdnsservers", interfaceName, dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	}

	return nil
}

func (m *MacOSNetworkManager) SetDHCP(interfaceName string) error {
	cmd := exec.Command("networksetup", "-setdhcp", interfaceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 清除DNS设置
	cmd = exec.Command("networksetup", "-setdnsservers", interfaceName, "empty")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("清除DNS设置失败: %v", err)
	}

	return nil
}

func (m *MacOSNetworkManager) SetDHCPWithDNS(interfaceName string, dns string) error {
	cmd := exec.Command("networksetup", "-setdhcp", interfaceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 设置静态DNS（在DHCP模式下）
	if dns != "" {
		cmd = exec.Command("networksetup", "-setdnsservers", interfaceName, dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	} else {
		// 如果没有指定DNS，则清除DNS设置
		cmd = exec.Command("networksetup", "-setdnsservers", interfaceName, "empty")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("清除DNS设置失败: %v", err)
		}
	}

	return nil
}

func (m *MacOSNetworkManager) GetCurrentConfig(interfaceName string) (*InterfaceInfo, error) {
	interfaces, err := m.GetInterfaces()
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
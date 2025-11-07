// +build windows

package network

import (
	"fmt"
	"net"
	"os/exec"
)

// Windows网络管理器实现
type WindowsNetworkManager struct{}

func (w *WindowsNetworkManager) GetInterfaces() ([]InterfaceInfo, error) {
	// 使用Go标准库获取网络接口（最可靠，跨语言）
	goInterfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %v", err)
	}

	var interfaces []InterfaceInfo
	for _, goIface := range goInterfaces {
		// 跳过回环接口
		if goIface.Flags&net.FlagLoopback != 0 {
			continue
		}

		iface := InterfaceInfo{
			Name:        goIface.Name,
			Description: goIface.Name,
			MACAddress:  goIface.HardwareAddr.String(),
			IsUp:        goIface.Flags&net.FlagUp != 0,
		}

		// 获取IP地址
		addrs, err := goIface.Addrs()
		if err == nil && len(addrs) > 0 {
			for _, addr := range addrs {
				if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						iface.IPAddress = ipnet.IP.String()
						break
					}
				}
			}
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}

func (w *WindowsNetworkManager) SetStaticIP(interfaceName string, ip string, subnetMask string, gateway string, dns string) error {
	// 使用netsh命令设置静态IP
	cmd := exec.Command("netsh", "interface", "ip", "set", "address", 
		"name="+interfaceName, "static", ip, subnetMask, gateway)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置静态IP失败: %v", err)
	}

	// 设置DNS
	if dns != "" {
		cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
			"name="+interfaceName, "static", dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	}

	return nil
}

func (w *WindowsNetworkManager) SetDHCP(interfaceName string) error {
	// 使用netsh命令设置为DHCP
	cmd := exec.Command("netsh", "interface", "ip", "set", "address", 
		"name="+interfaceName, "dhcp")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 设置DNS为DHCP
	cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
		"name="+interfaceName, "dhcp")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DNS DHCP失败: %v", err)
	}

	return nil
}

func (w *WindowsNetworkManager) GetCurrentConfig(interfaceName string) (*InterfaceInfo, error) {
	interfaces, err := w.GetInterfaces()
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
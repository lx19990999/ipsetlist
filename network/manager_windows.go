// +build windows

package network

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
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
	// 验证输入
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("无效的IP地址格式: %s", ip)
	}
	if net.ParseIP(subnetMask) == nil {
		return fmt.Errorf("无效的子网掩码格式: %s", subnetMask)
	}
	if gateway != "" && net.ParseIP(gateway) == nil {
		return fmt.Errorf("无效的网关地址格式: %s", gateway)
	}

	// 设置静态IP地址
	cmd := exec.Command("netsh", "interface", "ip", "set", "address", 
		"name="+interfaceName, "static", ip, subnetMask, gateway)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置静态IP失败: %v, 输出: %s", err, string(output))
	}

	// 设置DNS服务器
	if dns != "" {
		// 验证DNS格式
		dnsServers := strings.Split(dns, ",")
		for _, server := range dnsServers {
			server = strings.TrimSpace(server)
			if net.ParseIP(server) == nil {
				return fmt.Errorf("无效的DNS地址格式: %s", server)
			}
		}
		
		// 设置主DNS
		cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
			"name="+interfaceName, "static", strings.TrimSpace(dnsServers[0]))
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("设置DNS失败: %v, 输出: %s", err, string(output))
		}
		
		// 添加备用DNS
		if len(dnsServers) > 1 {
			for i := 1; i < len(dnsServers); i++ {
				cmd = exec.Command("netsh", "interface", "ip", "add", "dns", 
					"name="+interfaceName, "addr="+strings.TrimSpace(dnsServers[i]), "index="+fmt.Sprintf("%d", i+1))
				output, err = cmd.CombinedOutput()
				if err != nil {
					return fmt.Errorf("设置备用DNS失败: %v, 输出: %s", err, string(output))
				}
			}
		}
	}

	return nil
}

func (w *WindowsNetworkManager) SetDHCP(interfaceName string) error {
	// 首先检查DHCP状态 - 只在DHCP未启用时设置为DHCP
	cmd := exec.Command("netsh", "interface", "ip", "show", "config", "name="+interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("获取接口配置失败: %v, 输出: %s", err, string(output))
	}
	
	outputStr := strings.ToLower(string(output))
	dhcpAlreadyEnabled := strings.Contains(outputStr, "dhcp enabled: yes") || 
		strings.Contains(outputStr, "dhcp 已启用: 是") ||
		strings.Contains(outputStr, "dhcp enabled") && strings.Contains(outputStr, "yes")
	
	// 如果DHCP未启用，则设置为DHCP
	if !dhcpAlreadyEnabled {
		// 使用netsh命令设置为DHCP
		cmd = exec.Command("netsh", "interface", "ip", "set", "address", 
			"name="+interfaceName, "dhcp")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("设置DHCP失败: %v, 输出: %s", err, string(output))
		}
	}

	// 设置DNS为DHCP
	cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
		"name="+interfaceName, "dhcp")
	output, err = cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置DNS DHCP失败: %v, 输出: %s", err, string(output))
	}

	return nil
}

func (w *WindowsNetworkManager) SetDHCPWithDNS(interfaceName string, dns string) error {
	// 首先检查DHCP状态 - 只在DHCP未启用时设置为DHCP
	cmd := exec.Command("netsh", "interface", "ip", "show", "config", "name="+interfaceName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("获取接口配置失败: %v, 输出: %s", err, string(output))
	}
	
	outputStr := strings.ToLower(string(output))
	dhcpAlreadyEnabled := strings.Contains(outputStr, "dhcp enabled: yes") || 
		strings.Contains(outputStr, "dhcp 已启用: 是") ||
		strings.Contains(outputStr, "dhcp enabled") && strings.Contains(outputStr, "yes")
	
	// 如果DHCP未启用，则设置为DHCP
	if !dhcpAlreadyEnabled {
		cmd = exec.Command("netsh", "interface", "ip", "set", "address", 
			"name="+interfaceName, "dhcp")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("设置DHCP失败: %v, 输出: %s", err, string(output))
		}
	}

	// 设置静态DNS（在DHCP模式下）
	if dns != "" {
		// 验证DNS格式
		dnsServers := strings.Split(dns, ",")
		for _, server := range dnsServers {
			server = strings.TrimSpace(server)
			if net.ParseIP(server) == nil {
				return fmt.Errorf("无效的DNS地址格式: %s", server)
			}
		}
		
		// 对于DHCP模式，使用不同的命令语法
		cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
			"name="+interfaceName, "static", dnsServers[0])
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("设置DNS失败: %v, 输出: %s", err, string(output))
		}
		
		// 如果有多个DNS服务器，添加备用DNS
		if len(dnsServers) > 1 {
			for i := 1; i < len(dnsServers); i++ {
				cmd = exec.Command("netsh", "interface", "ip", "add", "dns", 
					"name="+interfaceName, "addr="+strings.TrimSpace(dnsServers[i]), "index="+fmt.Sprintf("%d", i+1))
				output, err = cmd.CombinedOutput()
				if err != nil {
					return fmt.Errorf("设置备用DNS失败: %v, 输出: %s", err, string(output))
				}
			}
		}
	} else {
		// 如果没有指定DNS，则设置为DHCP
		cmd = exec.Command("netsh", "interface", "ip", "set", "dns", 
			"name="+interfaceName, "dhcp")
		output, err = cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("设置DNS DHCP失败: %v, 输出: %s", err, string(output))
		}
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
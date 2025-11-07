// +build linux

package network

import (
	"fmt"
	"net"
	"os/exec"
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
	// Linux系统使用nmcli命令（NetworkManager）
	cmd := exec.Command("nmcli", "con", "mod", interfaceName, "ipv4.addresses", ip+"/"+subnetMask)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置IP地址失败: %v", err)
	}

	if gateway != "" {
		cmd = exec.Command("nmcli", "con", "mod", interfaceName, "ipv4.gateway", gateway)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置网关失败: %v", err)
		}
	}

	if dns != "" {
		cmd = exec.Command("nmcli", "con", "mod", interfaceName, "ipv4.dns", dns)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置DNS失败: %v", err)
		}
	}

	// 设置为手动模式
	cmd = exec.Command("nmcli", "con", "mod", interfaceName, "ipv4.method", "manual")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置手动模式失败: %v", err)
	}

	// 重新激活连接
	cmd = exec.Command("nmcli", "con", "up", interfaceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("激活连接失败: %v", err)
	}

	return nil
}

func (l *LinuxNetworkManager) SetDHCP(interfaceName string) error {
	cmd := exec.Command("nmcli", "con", "mod", interfaceName, "ipv4.method", "auto")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("设置DHCP失败: %v", err)
	}

	// 重新激活连接
	cmd = exec.Command("nmcli", "con", "up", interfaceName)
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
// +build windows

package network

import (
	"runtime"
)

type InterfaceInfo struct {
	Name        string
	Description string
	MACAddress  string
	IsUp        bool
	IPAddress   string
	Gateway     string
	DNS         []string
}

type NetworkManager interface {
	GetInterfaces() ([]InterfaceInfo, error)
	SetStaticIP(interfaceName string, ip string, subnetMask string, gateway string, dns string) error
	SetDHCP(interfaceName string) error
	SetDHCPWithDNS(interfaceName string, dns string) error
	GetCurrentConfig(interfaceName string) (*InterfaceInfo, error)
}

func GetNetworkManager() NetworkManager {
	if runtime.GOOS == "windows" {
		return &WindowsNetworkManager{}
	}
	return nil
}
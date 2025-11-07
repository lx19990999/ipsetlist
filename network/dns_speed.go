package network

import (
	"context"
	"net"
	"sort"
	"sync"
	"time"
)

// DNSServer 表示DNS服务器信息
type DNSServer struct {
	Name     string
	Address  string
	Delay    time.Duration
	Priority int
}

// DNSSpeedTest DNS测速功能
type DNSSpeedTest struct {
	testDomains []string
	timeout     time.Duration
}

// NewDNSSpeedTest 创建DNS测速器
func NewDNSSpeedTest() *DNSSpeedTest {
	return &DNSSpeedTest{
		testDomains: []string{"google.com", "cloudflare.com", "baidu.com"},
		timeout:     2 * time.Second,
	}
}

// TestDNSServers 测试DNS服务器延迟
func (d *DNSSpeedTest) TestDNSServers(servers []string) []DNSServer {
	var results []DNSServer
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, server := range servers {
		wg.Add(1)
		go func(addr string) {
			defer wg.Done()

			delay := d.testDNSServer(addr)
			
			mu.Lock()
			results = append(results, DNSServer{
				Name:     GetDNSName(addr),
				Address:  addr,
				Delay:    delay,
				Priority: 1,
			})
			mu.Unlock()
		}(server)
	}

	wg.Wait()

	// 按延迟升序排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].Delay < results[j].Delay
	})

	return results
}

// testDNSServer 测试单个DNS服务器
func (d *DNSSpeedTest) testDNSServer(server string) time.Duration {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: d.timeout,
			}
			return d.DialContext(ctx, network, server+":53")
		},
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), d.timeout)
	defer cancel()

	// 测试多个域名，取最快的结果
	var minDelay time.Duration = d.timeout
	
	for _, domain := range d.testDomains {
		_, err := resolver.LookupHost(ctx, domain)
		if err == nil {
			delay := time.Since(start)
			if delay < minDelay {
				minDelay = delay
			}
		}
	}

	return minDelay
}

// TestSingleDNSServer 测试单个DNS服务器延迟（公开方法）
func (d *DNSSpeedTest) TestSingleDNSServer(server string) time.Duration {
	return d.testDNSServer(server)
}

// GetDNSName 获取DNS服务器名称（导出函数）
func GetDNSName(addr string) string {
	dnsNames := map[string]string{
		"8.8.8.8":          "Google Primary",
		"8.8.4.4":          "Google Secondary",
		"1.1.1.1":          "Cloudflare Primary",
		"1.0.0.1":          "Cloudflare Secondary",
		"9.9.9.9":          "Quad9 Primary",
		"149.112.112.112":  "Quad9 Secondary",
		"114.114.114.114":  "114DNS Primary",
		"114.114.115.115":  "114DNS Secondary",
		"223.5.5.5":        "AliDNS Primary",
		"223.6.6.6":        "AliDNS Secondary",
		"208.67.222.222":   "OpenDNS Primary",
		"208.67.220.220":   "OpenDNS Secondary",
	}

	if name, ok := dnsNames[addr]; ok {
		return name
	}
	return "Unknown DNS"
}

// LoadCommonDNS 从文件加载常用DNS
func LoadCommonDNS(filename string) []string {
	// 这里可以读取dns.txt文件
	// 暂时返回常用DNS列表
	return []string{
		"8.8.8.8",
		"8.8.4.4",
		"1.1.1.1",
		"1.0.0.1",
		"9.9.9.9",
		"114.114.114.114",
		"223.5.5.5",
		"208.67.222.222",
	}
}
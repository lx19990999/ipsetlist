package network

import (
	"context"
	"net"
	"os"
	"sort"
	"strings"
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
	Timeout     time.Duration // 超时时间（导出字段）
	MaxWorkers  int           // 最大并发数（导出字段）
	Retries     int           // 重试次数（导出字段）
}

// NewDNSSpeedTest 创建DNS测速器
func NewDNSSpeedTest() *DNSSpeedTest {
	return &DNSSpeedTest{
		testDomains: []string{"google.com", "cloudflare.com", "baidu.com", "github.com", "stackoverflow.com"},
		Timeout:     2 * time.Second,
		MaxWorkers:  10, // 限制并发数避免网络拥塞
		Retries:     2,  // 失败时重试2次
	}
}

// TestDNSServers 测试DNS服务器延迟（带并发控制）
func (d *DNSSpeedTest) TestDNSServers(servers []string) []DNSServer {
	var results []DNSServer
	var wg sync.WaitGroup
	var mu sync.Mutex
	
	// 创建信号量控制并发数
	semaphore := make(chan struct{}, d.MaxWorkers)
	
	for _, server := range servers {
		wg.Add(1)
		go func(addr string) {
			defer wg.Done()
			
			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			
			// 测试DNS服务器（带重试机制）
			delay := d.testDNSServerWithRetry(addr)
			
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

// testDNSServerWithRetry 测试DNS服务器（带重试机制）
func (d *DNSSpeedTest) testDNSServerWithRetry(server string) time.Duration {
	var bestDelay time.Duration = d.Timeout
	
	for i := 0; i <= d.Retries; i++ {
		delay := d.testDNSServer(server)
		if delay < bestDelay {
			bestDelay = delay
		}
		
		// 如果第一次就很快，不需要重试
		if i == 0 && delay < 200*time.Millisecond {
			break
		}
		
		// 重试前等待一小段时间
		if i < d.Retries {
			time.Sleep(100 * time.Millisecond)
		}
	}
	
	return bestDelay
}

// testDNSServer 测试单个DNS服务器
func (d *DNSSpeedTest) testDNSServer(server string) time.Duration {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := net.Dialer{
				Timeout: d.Timeout,
			}
			return dialer.DialContext(ctx, network, server+":53")
		},
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), d.Timeout)
	defer cancel()

	// 测试多个域名，取最快的结果
	var minDelay time.Duration = d.Timeout
	var successCount int
	
	for _, domain := range d.testDomains {
		_, err := resolver.LookupHost(ctx, domain)
		if err == nil {
			delay := time.Since(start)
			if delay < minDelay {
				minDelay = delay
			}
			successCount++
		}
	}
	
	// 如果都没有成功，返回超时
	if successCount == 0 {
		return d.Timeout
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
	// 如果指定了文件名，优先从指定文件加载
	if filename != "" {
		return loadDNSFromFile(filename)
	}
	
	// 尝试从默认的dns.txt文件加载
	return loadDNSFromFile("dns.txt")
}

// loadDNSFromFile 从文件加载DNS服务器列表
func loadDNSFromFile(filename string) []string {
	content, err := os.ReadFile(filename)
	if err != nil {
		// 如果文件不存在，返回默认列表
		return getDefaultDNSList()
	}
	
	var servers []string
	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			// 提取IP地址（格式：IP # 注释）
			parts := strings.Fields(line)
			if len(parts) > 0 {
				ip := parts[0]
				if net.ParseIP(ip) != nil {
					servers = append(servers, ip)
				}
			}
		}
	}
	
	// 如果没有找到有效的DNS服务器，返回默认列表
	if len(servers) == 0 {
		return getDefaultDNSList()
	}
	
	return servers
}

// getDefaultDNSList 获取默认DNS列表
func getDefaultDNSList() []string {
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
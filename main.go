package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"ipsetlist/config"
	"ipsetlist/network"
)

type App struct {
	app             fyne.App
	window          fyne.Window
	networkManager  network.NetworkManager
	config          *config.Config
	dnsSpeedTest    *network.DNSSpeedTest
	
	// UI组件
	interfaceSelect *widget.Select
	profileSelect   *widget.Select
	ipEntry         *widget.Entry
	subnetEntry     *widget.Entry
	gatewayEntry    *widget.Entry
	dnsEntry        *widget.Entry
	dnsSpeedButton  *widget.Button
	
	staticRadio     *widget.RadioGroup
	saveButton      *widget.Button
	applyButton     *widget.Button
	refreshButton   *widget.Button
}

func NewApp() *App {
	return &App{}
}

func (a *App) Initialize() error {
	// 初始化Fyne应用
	a.app = app.New()
	a.window = a.app.NewWindow("IP设置工具")
	a.window.Resize(fyne.NewSize(650, 500)) // 简化窗口大小

	// 初始化网络管理器
	a.networkManager = network.GetNetworkManager()
	if a.networkManager == nil {
		return fmt.Errorf("不支持的操作系统")
	}

	// 初始化DNS测速器
	a.dnsSpeedTest = network.NewDNSSpeedTest()

	// 加载配置
	var err error
	a.config, err = config.LoadConfig()
	if err != nil {
		return fmt.Errorf("加载配置失败: %v", err)
	}

	return nil
}

func (a *App) buildUI() {
	// 网络接口选择
	interfaceLabel := widget.NewLabel("选择网络接口:")
	a.interfaceSelect = widget.NewSelect([]string{}, nil)
	a.interfaceSelect.SetSelected("请选择接口")

	// 配置方案选择
	profileLabel := widget.NewLabel("配置方案:")
	a.profileSelect = widget.NewSelect([]string{}, a.onProfileSelected)
	a.profileSelect.SetSelected("请选择方案")

	// IP类型选择
	ipTypeLabel := widget.NewLabel("IP设置类型:")
	a.staticRadio = widget.NewRadioGroup([]string{"静态IP", "DHCP"}, a.onIPTypeChanged)
	a.staticRadio.SetSelected("静态IP")

	// IP配置输入
	ipConfigLabel := widget.NewLabel("IP配置:")
	a.ipEntry = widget.NewEntry()
	a.ipEntry.SetPlaceHolder("例如: 192.168.1.100")
	
	a.subnetEntry = widget.NewEntry()
	a.subnetEntry.SetPlaceHolder("例如: 255.255.255.0")
	
	a.gatewayEntry = widget.NewEntry()
	a.gatewayEntry.SetPlaceHolder("例如: 192.168.1.1")
	
	a.dnsEntry = widget.NewEntry()
	a.dnsEntry.SetPlaceHolder("例如: 8.8.8.8")
	
	// DNS测速按钮
	a.dnsSpeedButton = widget.NewButton("DNS测速", a.onDNSSpeedTest)
	a.dnsSpeedButton.Importance = widget.HighImportance

	// 按钮
	a.saveButton = widget.NewButton("保存方案", a.onSaveProfile)
	a.applyButton = widget.NewButton("应用设置", a.onApplySettings)
	a.applyButton.Importance = widget.HighImportance
	a.refreshButton = widget.NewButton("刷新接口", a.refreshInterfaces)

	// 布局
	content := container.NewVBox(
		container.NewHBox(interfaceLabel, a.interfaceSelect, a.refreshButton),
		widget.NewSeparator(),
		container.NewHBox(profileLabel, a.profileSelect),
		widget.NewSeparator(),
		ipTypeLabel,
		a.staticRadio,
		widget.NewSeparator(),
		ipConfigLabel,
		widget.NewForm(
			widget.NewFormItem("IP地址:", a.ipEntry),
			widget.NewFormItem("子网掩码:", a.subnetEntry),
			widget.NewFormItem("默认网关:", a.gatewayEntry),
			widget.NewFormItem("DNS服务器:", a.dnsEntry),
		),
		widget.NewSeparator(),
		container.NewHBox(a.dnsSpeedButton, layout.NewSpacer(), a.saveButton, a.applyButton),
	)

	a.window.SetContent(content)

	// 初始化数据
	a.refreshInterfaces()
	a.refreshProfiles()
	a.updateUIState()
}



// onProfileSelected 配置方案选择处理
func (a *App) onProfileSelected(profileName string) {
	if profileName == "请选择方案" {
		return
	}

	profile := a.config.GetProfile(profileName)
	if profile == nil {
		return
	}

	// 安全地更新UI组件
	if a.interfaceSelect != nil {
		a.interfaceSelect.SetSelected(profile.Interface)
	}

	// 更新IP类型
	if a.staticRadio != nil {
		if profile.Type == "dhcp" {
			a.staticRadio.SetSelected("DHCP")
			// DHCP模式下也支持DNS配置
			if profile.IPConfig != nil && a.dnsEntry != nil {
				a.dnsEntry.SetText(profile.IPConfig.DNS)
			}
		} else {
			a.staticRadio.SetSelected("静态IP")
			if profile.IPConfig != nil {
				if a.ipEntry != nil {
					a.ipEntry.SetText(profile.IPConfig.IPAddress)
				}
				if a.subnetEntry != nil {
					a.subnetEntry.SetText(profile.IPConfig.SubnetMask)
				}
				if a.gatewayEntry != nil {
					a.gatewayEntry.SetText(profile.IPConfig.Gateway)
				}
				if a.dnsEntry != nil {
					a.dnsEntry.SetText(profile.IPConfig.DNS)
				}
			}
		}
	}
}

// onIPTypeChanged IP类型变化处理
func (a *App) onIPTypeChanged(ipType string) {
	a.updateUIState()
}

// onDNSSpeedTest DNS测速按钮点击处理
func (a *App) onDNSSpeedTest() {
	go func() {
		a.window.SetTitle("IP设置工具 - DNS测速中...")
		
		// 从dns.txt文件加载DNS列表
		dnsServers := a.loadDNSServers()
		if len(dnsServers) == 0 {
			dialog.ShowError(fmt.Errorf("未找到DNS服务器列表"), a.window)
			a.window.SetTitle("IP设置工具")
			return
		}
		
		// 显示简洁的测速对话框
		a.showSimpleDNSSpeedTest(dnsServers)
	}()
}

// refreshProfiles 刷新配置方案列表
func (a *App) refreshProfiles() {
	var profileNames []string
	profileNames = append(profileNames, "请选择方案")
	
	for _, profile := range a.config.Profiles {
		profileNames = append(profileNames, profile.Name)
	}
	
	a.profileSelect.Options = profileNames
	a.profileSelect.SetSelected("请选择方案")
}

// updateUIState 更新UI状态
func (a *App) updateUIState() {
	if a.staticRadio == nil {
		return
	}
	
	isStatic := a.staticRadio.Selected == "静态IP"
	
	if a.ipEntry != nil {
		a.ipEntry.Disable()
	}
	if a.subnetEntry != nil {
		a.subnetEntry.Disable()
	}
	if a.gatewayEntry != nil {
		a.gatewayEntry.Disable()
	}
	if a.saveButton != nil {
		a.saveButton.Disable()
	}
	
	// DNS输入框在两种模式下都可用
	if a.dnsEntry != nil {
		a.dnsEntry.Enable()
	}
	
	if isStatic {
		if a.ipEntry != nil {
			a.ipEntry.Enable()
		}
		if a.subnetEntry != nil {
			a.subnetEntry.Enable()
		}
		if a.gatewayEntry != nil {
			a.gatewayEntry.Enable()
		}
		if a.saveButton != nil {
			a.saveButton.Enable()
		}
	}
}



// loadDNSServers 从文件加载DNS服务器列表
func (a *App) loadDNSServers() []string {
	// 从dns.txt文件读取DNS列表
	content, err := os.ReadFile("dns.txt")
	if err != nil {
		// 如果文件不存在，返回默认列表
		return network.LoadCommonDNS("")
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
	
	if len(servers) == 0 {
		return network.LoadCommonDNS("")
	}
	
	return servers
}

// showSimpleDNSSpeedTest 显示简洁的DNS测速对话框（无实时进度）
func (a *App) showSimpleDNSSpeedTest(dnsServers []string) {
	// 创建简洁的对话框内容
	content := container.NewVBox()
	
	// 标题和状态
	titleLabel := widget.NewLabel("DNS测速进行中...")
	statusLabel := widget.NewLabel(fmt.Sprintf("正在测试 %d 个DNS服务器，请稍候...", len(dnsServers)))
	
	content.Add(titleLabel)
	content.Add(statusLabel)
	
	// 结果显示区域
	resultsLabel := widget.NewLabel("")
	content.Add(resultsLabel)
	
	// 创建对话框
	dnsDialog := dialog.NewCustom("DNS测速", "取消", content, a.window)
	dnsDialog.Resize(fyne.NewSize(400, 300))
	
	// 启动测速goroutine
	go func() {
		// 使用DNS测速器测试所有服务器
		testResults := a.dnsSpeedTest.TestDNSServers(dnsServers)
		
		// 测速完成，更新UI
		a.window.SetTitle("IP设置工具 - DNS测速完成")
		titleLabel.SetText("DNS测速完成！")
		statusLabel.SetText(fmt.Sprintf("共测试 %d 个DNS服务器", len(dnsServers)))
		
		// 显示最快的结果（只显示前3个）
		if len(testResults) >= 1 {
			displayCount := 3
			if len(testResults) < displayCount {
				displayCount = len(testResults)
			}
			
			resultText := "最快的DNS服务器：\n"
			for i := 0; i < displayCount; i++ {
				result := testResults[i]
				delayText := fmt.Sprintf("%.1fms", float64(result.Delay.Microseconds())/1000)
				if result.Delay >= 2*time.Second {
					delayText = "超时"
				}
				resultText += fmt.Sprintf("%d. %s (%s) - %s\n", i+1, result.Name, result.Address, delayText)
			}
			resultsLabel.SetText(resultText)
			
			// 添加应用按钮
			applyButton := widget.NewButton("应用最快的DNS", func() {
				// 应用最快的DNS
				if len(testResults) >= 1 {
					dnsText := testResults[0].Address
					if len(testResults) >= 2 {
						dnsText += ", " + testResults[1].Address
					}
					a.dnsEntry.SetText(dnsText)
				}
				dnsDialog.Hide()
			})
			
			content.Add(widget.NewSeparator())
			content.Add(applyButton)
			content.Refresh()
		} else {
			resultsLabel.SetText("未找到可用的DNS服务器")
		}
	}()
	
	dnsDialog.Show()
}

// showDNSSpeedResults 显示DNS测速结果（已简化）
func (a *App) showDNSSpeedResults(results []network.DNSServer) {
	// DNS测速功能已简化，显示提示信息
	dialog.ShowInformation("提示", "DNS测速功能已简化，请直接在DNS输入框中输入DNS服务器地址", a.window)
}

func (a *App) refreshInterfaces() {
	interfaces, err := a.networkManager.GetInterfaces()
	if err != nil {
		dialog.ShowError(fmt.Errorf("获取网络接口失败: %v", err), a.window)
		return
	}

	var interfaceNames []string
	for _, iface := range interfaces {
		// 跳过回环接口
		if iface.Name == "lo" || iface.Name == "Loopback" {
			continue
		}
		interfaceNames = append(interfaceNames, iface.Name)
	}

	a.interfaceSelect.Options = interfaceNames
	if len(interfaceNames) > 0 {
		a.interfaceSelect.SetSelected(interfaceNames[0])
	}
}

// getDNSResults 获取DNS测速结果
func (a *App) onSaveProfile() {
	if a.interfaceSelect.Selected == "请选择接口" {
		dialog.ShowError(fmt.Errorf("请选择网络接口"), a.window)
		return
	}

	profileNameEntry := widget.NewEntry()
	profileNameEntry.SetPlaceHolder("输入方案名称")
	
	dialog := dialog.NewCustomConfirm("保存配置方案", "保存", "取消", 
		widget.NewForm(widget.NewFormItem("方案名称:", profileNameEntry)), 
		func(save bool) {
			if !save || profileNameEntry.Text == "" {
				return
			}

			profile := config.Profile{
				Name:      profileNameEntry.Text,
				Interface: a.interfaceSelect.Selected,
				Type:      "static",
			}

			if a.staticRadio.Selected == "DHCP" {
				profile.Type = "dhcp"
				// DHCP模式下也支持DNS配置
				if a.dnsEntry.Text != "" {
					profile.IPConfig = &config.IPConfig{
						DNS: a.dnsEntry.Text,
					}
				}
			} else {
				profile.IPConfig = &config.IPConfig{
					IPAddress:  a.ipEntry.Text,
					SubnetMask: a.subnetEntry.Text,
					Gateway:    a.gatewayEntry.Text,
					DNS:        a.dnsEntry.Text,
				}
			}

			a.config.AddProfile(profile)
			if err := config.SaveConfig(a.config); err != nil {
				dialog.ShowError(fmt.Errorf("保存配置失败: %v", err), a.window)
				return
			}

			a.refreshProfiles()
			dialog.ShowInformation("成功", "配置方案已保存", a.window)
		}, a.window)
	
	dialog.Resize(fyne.NewSize(400, 200))
	dialog.Show()
}

func (a *App) onApplySettings() {
	if a.interfaceSelect.Selected == "请选择接口" {
		dialog.ShowError(fmt.Errorf("请选择网络接口"), a.window)
		return
	}

	interfaceName := a.interfaceSelect.Selected
	var err error

	if a.staticRadio.Selected == "DHCP" {
		// DHCP模式下也支持DNS配置
		if a.dnsEntry.Text != "" {
			err = a.networkManager.SetDHCPWithDNS(interfaceName, a.dnsEntry.Text)
		} else {
			err = a.networkManager.SetDHCP(interfaceName)
		}
	} else {
		// 验证输入
		if a.ipEntry.Text == "" || a.subnetEntry.Text == "" {
			dialog.ShowError(fmt.Errorf("IP地址和子网掩码不能为空"), a.window)
			return
		}

		err = a.networkManager.SetStaticIP(interfaceName, 
			a.ipEntry.Text, 
			a.subnetEntry.Text, 
			a.gatewayEntry.Text, 
			a.dnsEntry.Text)
	}

	if err != nil {
		dialog.ShowError(fmt.Errorf("应用设置失败: %v", err), a.window)
		return
	}

	dialog.ShowInformation("成功", "网络设置已应用", a.window)
}

// showSaveDNSProfileDialog 显示保存DNS方案对话框（已简化）
func (a *App) showSaveDNSProfileDialog() {
	// DNS测速功能已简化，显示提示信息
	dialog.ShowInformation("提示", "请在DNS输入框中直接输入DNS服务器地址，如：8.8.8.8, 1.1.1.1", a.window)
}

// onDNSSettings DNS设置按钮处理
func (a *App) onDNSSettings() {
	// 创建设置对话框
	timeoutEntry := widget.NewEntry()
	timeoutEntry.SetText("2000")
	timeoutEntry.SetPlaceHolder("毫秒，如: 2000")
	
	workersEntry := widget.NewEntry()
	workersEntry.SetText("10")
	workersEntry.SetPlaceHolder("最大并发数，如: 10")
	
	retriesEntry := widget.NewEntry()
	retriesEntry.SetText("2")
	retriesEntry.SetPlaceHolder("重试次数，如: 2")
	
	content := widget.NewForm(
		widget.NewFormItem("超时时间 (毫秒):", timeoutEntry),
		widget.NewFormItem("最大并发数:", workersEntry),
		widget.NewFormItem("重试次数:", retriesEntry),
	)
	
	dialog := dialog.NewCustomConfirm("DNS测速设置", "保存", "取消", content, 
		func(save bool) {
			if !save {
				return
			}
			
			// 解析并验证输入
			timeout, err := strconv.Atoi(timeoutEntry.Text)
			if err != nil || timeout < 500 || timeout > 10000 {
				dialog.ShowError(fmt.Errorf("超时时间必须是500-10000之间的数字"), a.window)
				return
			}
			
			workers, err := strconv.Atoi(workersEntry.Text)
			if err != nil || workers < 1 || workers > 50 {
				dialog.ShowError(fmt.Errorf("并发数必须是1-50之间的数字"), a.window)
				return
			}
			
			retries, err := strconv.Atoi(retriesEntry.Text)
			if err != nil || retries < 0 || retries > 5 {
				dialog.ShowError(fmt.Errorf("重试次数必须是0-5之间的数字"), a.window)
				return
			}
			
			// 应用设置
			a.dnsSpeedTest.Timeout = time.Duration(timeout) * time.Millisecond
			a.dnsSpeedTest.MaxWorkers = workers
			a.dnsSpeedTest.Retries = retries
				
			dialog.ShowInformation("成功", "DNS测速设置已保存", a.window)
		}, a.window)
	
	dialog.Resize(fyne.NewSize(400, 300))
	dialog.Show()
}

func (a *App) Run() {
	a.buildUI()
	a.window.ShowAndRun()
}

func main() {
	// Windows平台隐藏控制台窗口
	if runtime.GOOS == "windows" {
		HideConsoleWindow()
	}
	
	app := NewApp()
	if err := app.Initialize(); err != nil {
		log.Fatal(err)
	}
	app.Run()
}
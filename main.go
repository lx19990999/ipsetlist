package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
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
	dnsList         *widget.List
	selectedDNS     []string
	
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
	a.window.Resize(fyne.NewSize(800, 600)) // 增加窗口大小以容纳DNS测速功能

	// 初始化网络管理器
	a.networkManager = network.GetNetworkManager()
	if a.networkManager == nil {
		return fmt.Errorf("不支持的操作系统")
	}

	// 初始化DNS测速器
	a.dnsSpeedTest = network.NewDNSSpeedTest()
	a.selectedDNS = make([]string, 0, 2)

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
	
	// DNS测速功能
	a.dnsSpeedButton = widget.NewButton("DNS测速", a.onDNSSpeedTest)
	a.dnsList = widget.NewList(
		func() int {
			return len(a.getDNSResults())
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewCheck("", nil),
				widget.NewLabel("DNS服务器"),
				widget.NewLabel("延迟"),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			results := a.getDNSResults()
			if i < len(results) {
				container := o.(*fyne.Container)
				check := container.Objects[0].(*widget.Check)
				nameLabel := container.Objects[1].(*widget.Label)
				delayLabel := container.Objects[2].(*widget.Label)
				
				result := results[i]
				nameLabel.SetText(result.Name + " (" + result.Address + ")")
				delayLabel.SetText(fmt.Sprintf("%.1fms", float64(result.Delay.Microseconds())/1000))
				
				// 设置复选框状态
				check.SetChecked(a.isDNSSelected(result.Address))
				check.OnChanged = func(checked bool) {
					a.onDNSSelectionChanged(result.Address, checked)
				}
			}
		},
	)

	// 按钮
	a.saveButton = widget.NewButton("保存方案", a.onSaveProfile)
	a.applyButton = widget.NewButton("应用设置", a.onApplySettings)
	a.refreshButton = widget.NewButton("刷新接口", a.onRefreshInterfaces)

	// DNS测速区域
	dnsSpeedLabel := widget.NewLabel("DNS测速:")
	dnsSpeedContainer := container.NewBorder(
		nil, nil, dnsSpeedLabel, a.dnsSpeedButton,
		container.NewVBox(
			a.dnsList,
		),
	)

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
		dnsSpeedContainer,
		widget.NewSeparator(),
		container.NewHBox(a.saveButton, a.applyButton),
	)

	a.window.SetContent(content)

	// 初始化数据
	a.refreshInterfaces()
	a.refreshProfiles()
	a.updateUIState()
}

// getDNSResults 获取DNS测速结果
func (a *App) getDNSResults() []network.DNSServer {
	// 这里应该返回实际的测速结果
	// 临时返回空列表
	return []network.DNSServer{}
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
		
		// 创建实时更新的测速对话框
		a.showRealtimeDNSSpeedTest(dnsServers)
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
	if a.dnsEntry != nil {
		a.dnsEntry.Disable()
	}
	if a.saveButton != nil {
		a.saveButton.Disable()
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
		if a.dnsEntry != nil {
			a.dnsEntry.Enable()
		}
		if a.saveButton != nil {
			a.saveButton.Enable()
		}
	}
}

// isDNSSelected 检查DNS是否被选中
func (a *App) isDNSSelected(addr string) bool {
	for _, selected := range a.selectedDNS {
		if selected == addr {
			return true
		}
	}
	return false
}

// onDNSSelectionChanged DNS选择变化处理
func (a *App) onDNSSelectionChanged(addr string, checked bool) {
	if checked {
		// 添加到选中列表（最多2个）
		if len(a.selectedDNS) < 2 {
			a.selectedDNS = append(a.selectedDNS, addr)
		} else {
			// 如果已经选择了2个，替换第一个
			a.selectedDNS[0] = a.selectedDNS[1]
			a.selectedDNS[1] = addr
		}
	} else {
		// 从选中列表移除
		for i, selected := range a.selectedDNS {
			if selected == addr {
				a.selectedDNS = append(a.selectedDNS[:i], a.selectedDNS[i+1:]...)
				break
			}
		}
	}
	
	// 更新DNS输入框
	a.updateDNSEntry()
}

// updateDNSEntry 更新DNS输入框
func (a *App) updateDNSEntry() {
	if len(a.selectedDNS) > 0 {
		dnsText := strings.Join(a.selectedDNS, ", ")
		a.dnsEntry.SetText(dnsText)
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

// showRealtimeDNSSpeedTest 显示实时DNS测速对话框
func (a *App) showRealtimeDNSSpeedTest(dnsServers []string) {
	// 创建对话框内容
	content := container.NewVBox()
	
	// 标题和状态
	titleLabel := widget.NewLabel("DNS测速进行中...")
	statusLabel := widget.NewLabel(fmt.Sprintf("正在测试 %d 个DNS服务器", len(dnsServers)))
	progressLabel := widget.NewLabel("准备开始测试...")
	
	content.Add(titleLabel)
	content.Add(statusLabel)
	content.Add(progressLabel)
	content.Add(widget.NewSeparator())
	
	// 实时结果容器
	resultsContainer := container.NewVBox()
	content.Add(resultsContainer)
	
	// 创建滚动容器
	scroll := container.NewScroll(content)
	scroll.SetMinSize(fyne.NewSize(500, 400))
	
	// 创建对话框
	dnsDialog := dialog.NewCustom("DNS实时测速", "取消", scroll, a.window)
	dnsDialog.Resize(fyne.NewSize(550, 450))
	
	// 用于更新UI的通道
	updateChan := make(chan network.DNSServer, len(dnsServers))
	doneChan := make(chan bool)
	
	// 启动测速goroutine
	go func() {
		a.window.SetTitle("IP设置工具 - DNS测速中...")
		
		// 使用通道来收集实时结果
		var wg sync.WaitGroup
		var mu sync.Mutex
		var completedCount int
		
		for i, server := range dnsServers {
			wg.Add(1)
			go func(index int, addr string) {
				defer wg.Done()
				
				// 测试单个DNS服务器
				delay := a.dnsSpeedTest.TestSingleDNSServer(addr)
				
				mu.Lock()
				completedCount++
				mu.Unlock()
				
				// 发送结果到更新通道
				updateChan <- network.DNSServer{
					Name:     network.GetDNSName(addr),
					Address:  addr,
					Delay:    delay,
					Priority: index,
				}
			}(i, server)
		}
		
		// 等待所有测试完成
		go func() {
			wg.Wait()
			close(updateChan)
			doneChan <- true
		}()
	}()
	
	// UI更新goroutine
	go func() {
		var results []network.DNSServer
		var resultLabels []*widget.Label
		
		for result := range updateChan {
			results = append(results, result)
			
			// 按延迟排序
			sort.Slice(results, func(i, j int) bool {
				return results[i].Delay < results[j].Delay
			})
			
			// 更新进度
			statusLabel.SetText(fmt.Sprintf("已测试 %d/%d 个DNS服务器", len(results), len(dnsServers)))
			
			// 显示最新结果（最多显示15个）
			maxDisplay := 15
			if len(results) < maxDisplay {
				maxDisplay = len(results)
			}
			
			// 清除旧的结果标签
			for _, label := range resultLabels {
				resultsContainer.Remove(label)
			}
			resultLabels = nil
			
			// 添加新的结果
			for i := 0; i < maxDisplay; i++ {
				result := results[i]
				delayText := fmt.Sprintf("%.1fms", float64(result.Delay.Microseconds())/1000)
				if result.Delay >= 2*time.Second {
					delayText = "超时"
				}
				
				resultText := fmt.Sprintf("%d. %s (%s) - %s", i+1, result.Name, result.Address, delayText)
				resultLabel := widget.NewLabel(resultText)
				resultLabels = append(resultLabels, resultLabel)
				resultsContainer.Add(resultLabel)
			}
			
			// 更新UI
			resultsContainer.Refresh()
			content.Refresh()
		}
		
		// 测试完成
		<-doneChan
		a.window.SetTitle("IP设置工具 - DNS测速完成")
		titleLabel.SetText("DNS测速完成！")
		statusLabel.SetText(fmt.Sprintf("共测试 %d 个DNS服务器，显示前 %d 个结果", len(dnsServers), len(results)))
		
		// 添加选择按钮
		if len(results) >= 2 {
			selectButton := widget.NewButton("选择最快的2个DNS", func() {
				a.selectedDNS = []string{results[0].Address, results[1].Address}
				a.updateDNSEntry()
				dnsDialog.Hide()
			})
			resultsContainer.Add(widget.NewSeparator())
			resultsContainer.Add(selectButton)
			resultsContainer.Refresh()
		}
	}()
	
	dnsDialog.Show()
}

// showDNSSpeedResults 显示DNS测速结果（备用函数）
func (a *App) showDNSSpeedResults(results []network.DNSServer) {
	// 创建结果对话框
	content := container.NewVBox()
	
	// 添加说明
	content.Add(widget.NewLabel("DNS测速结果（按延迟升序排列）："))
	content.Add(widget.NewLabel(""))
	
	// 显示前10个结果
	maxDisplay := 10
	if len(results) < maxDisplay {
		maxDisplay = len(results)
	}
	
	for i := 0; i < maxDisplay; i++ {
		result := results[i]
		delayText := fmt.Sprintf("%.1fms", float64(result.Delay.Microseconds())/1000)
		if result.Delay >= 2*time.Second {
			delayText = "超时"
		}
		
		row := container.NewHBox(
			widget.NewLabel(result.Name),
			widget.NewLabel(result.Address),
			widget.NewLabel(delayText),
		)
		content.Add(row)
	}
	
	// 添加选择按钮
	content.Add(widget.NewLabel(""))
	selectButton := widget.NewButton("选择最快的2个DNS", func() {
		if len(results) >= 2 {
			a.selectedDNS = []string{results[0].Address, results[1].Address}
			a.updateDNSEntry()
		}
	})
	content.Add(selectButton)
	
	dialog.ShowCustom("DNS测速结果", "关闭", content, a.window)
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
		err = a.networkManager.SetDHCP(interfaceName)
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

func (a *App) onRefreshInterfaces() {
	a.refreshInterfaces()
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
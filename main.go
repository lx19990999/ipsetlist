package main

import (
	"fmt"
	"log"
	"runtime"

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
	
	// UI组件
	interfaceSelect *widget.Select
	profileSelect   *widget.Select
	ipEntry         *widget.Entry
	subnetEntry     *widget.Entry
	gatewayEntry    *widget.Entry
	dnsEntry        *widget.Entry
	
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
	a.window.Resize(fyne.NewSize(600, 500))

	// 初始化网络管理器
	a.networkManager = network.GetNetworkManager()
	if a.networkManager == nil {
		return fmt.Errorf("不支持的操作系统")
	}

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

	// 按钮
	a.saveButton = widget.NewButton("保存方案", a.onSaveProfile)
	a.applyButton = widget.NewButton("应用设置", a.onApplySettings)
	a.refreshButton = widget.NewButton("刷新接口", a.onRefreshInterfaces)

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
		container.NewHBox(a.saveButton, a.applyButton),
	)

	a.window.SetContent(content)

	// 初始化数据
	a.refreshInterfaces()
	a.refreshProfiles()
	a.updateUIState()
}

func (a *App) refreshInterfaces() {
	interfaces, err := a.networkManager.GetInterfaces()
	if err != nil {
		dialog.ShowError(fmt.Errorf("获取网络接口失败: %v", err), a.window)
		return
	}

	var interfaceNames []string
	for _, iface := range interfaces {
		interfaceNames = append(interfaceNames, iface.Name)
	}

	a.interfaceSelect.Options = interfaceNames
	if len(interfaceNames) > 0 {
		a.interfaceSelect.SetSelected(interfaceNames[0])
	}
}

func (a *App) refreshProfiles() {
	var profileNames []string
	for _, profile := range a.config.Profiles {
		profileNames = append(profileNames, profile.Name)
	}
	
	a.profileSelect.Options = profileNames
	if len(profileNames) > 0 {
		a.profileSelect.SetSelected("请选择方案")
	}
}

func (a *App) onProfileSelected(profileName string) {
	if profileName == "请选择方案" {
		return
	}

	profile := a.config.GetProfile(profileName)
	if profile == nil {
		return
	}

	// 更新UI
	a.interfaceSelect.SetSelected(profile.Interface)
	
	if profile.Type == "dhcp" {
		a.staticRadio.SetSelected("DHCP")
	} else {
		a.staticRadio.SetSelected("静态IP")
		if profile.IPConfig != nil {
			a.ipEntry.SetText(profile.IPConfig.IPAddress)
			a.subnetEntry.SetText(profile.IPConfig.SubnetMask)
			a.gatewayEntry.SetText(profile.IPConfig.Gateway)
			a.dnsEntry.SetText(profile.IPConfig.DNS)
		}
	}
}

func (a *App) onIPTypeChanged(ipType string) {
	a.updateUIState()
}

func (a *App) updateUIState() {
	// 检查staticRadio是否为nil，避免空指针错误
	if a.staticRadio == nil {
		return
	}
	
	isStatic := a.staticRadio.Selected == "静态IP"
	
	// 检查输入框是否为nil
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
	}
}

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
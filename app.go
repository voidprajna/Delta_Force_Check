package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ========== 数据结构 ==========

// CheckStatus 检测结果状态
type CheckStatus string

const (
	StatusPass    CheckStatus = "pass"
	StatusWarning CheckStatus = "warning"
	StatusDanger  CheckStatus = "danger"
	StatusInfo    CheckStatus = "info"
)

// CheckItem 单项检测结果
type CheckItem struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Category string      `json:"category"`
	Status   CheckStatus `json:"status"`
	Detail   string      `json:"detail"`
	Solution string      `json:"solution"`
}

// CheckResult 完整检测结果
type CheckResult struct {
	Items      []CheckItem `json:"items"`
	Summary    Summary      `json:"summary"`
	CheckedAt  string       `json:"checkedAt"`
	SystemInfo SystemInfo   `json:"systemInfo"`
}

// Summary 检测汇总
type Summary struct {
	Total   int `json:"total"`
	Pass    int `json:"pass"`
	Warning int `json:"warning"`
	Danger  int `json:"danger"`
	Info    int `json:"info"`
	Score   int `json:"score"`
}

// SystemInfo 系统信息
type SystemInfo struct {
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Hostname     string `json:"hostname"`
	Username     string `json:"username"`
	CPU          string `json:"cpu"`
	CPUCores     int    `json:"cpuCores"`
	Memory       string `json:"memory"`
	GPU          string `json:"gpu"`
}

// App 应用结构体
type App struct {
	ctx context.Context

	systemInfoOnce sync.Once
	systemInfo     SystemInfo
}

// NewApp 创建新应用
func NewApp() *App {
	return &App{}
}

// OnStartup Wails启动时调用
func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx
}

// ========== 系统信息采集 ==========

// GetSystemInfo 获取系统信息（静态字段缓存，内存实时刷新）
func (a *App) GetSystemInfo() SystemInfo {
	a.systemInfoOnce.Do(func() {
		host, _ := os.Hostname()
		user := os.Getenv("USERNAME")

		info := SystemInfo{
			OS:           runtime.GOOS,
			Architecture: runtime.GOARCH,
			Hostname:     host,
			Username:     user,
			CPUCores:     runtime.NumCPU(),
		}

		if cpuName := getCPUName(); cpuName != "" {
			info.CPU = cpuName
		}
		if gpu := getGPUInfo(); gpu != "" {
			info.GPU = gpu
		}
		if osVersion := getWindowsVersion(); osVersion != "" {
			info.OS = osVersion
		}

		a.systemInfo = info
	})

	info := a.systemInfo
	if mem, err := getMemoryInfo(); err == nil {
		info.Memory = mem
	}
	return info
}

// ========== 主检测入口 ==========

// RunCheck 执行检测：CPU 虚拟化 / VT-d / 内核隔离 / Hyper-V
func (a *App) RunCheck() CheckResult {
	result := CheckResult{
		CheckedAt:  time.Now().Format("2006-01-02 15:04:05"),
		SystemInfo: a.GetSystemInfo(),
	}

	var items []CheckItem
	items = append(items, a.checkCPUVirtualization()...)
	items = append(items, a.checkVTD()...)
	items = append(items, a.checkCoreIsolation()...)
	items = append(items, a.checkHyperV()...)

	result.Items = items
	result.Summary = a.calculateSummary(items)

	wailsRuntime.EventsEmit(a.ctx, "check:complete", result)

	return result
}

// calculateSummary 计算汇总
func (a *App) calculateSummary(items []CheckItem) Summary {
	s := Summary{Total: len(items)}
	for _, item := range items {
		switch item.Status {
		case StatusPass:
			s.Pass++
		case StatusWarning:
			s.Warning++
		case StatusDanger:
			s.Danger++
		case StatusInfo:
			s.Info++
		}
	}
	if s.Total > 0 {
		s.Score = (s.Pass*100 + s.Warning*50) / s.Total
	}
	return s
}

// ========== 1. CPU 虚拟化（VT-x / AMD-V） ==========

type cpuVirtualizationState struct {
	Supported bool
	Enabled   bool
	OK        bool
}

func (a *App) checkCPUVirtualization() []CheckItem {
	state := queryCPUVirtualization()
	var items []CheckItem

	if !state.OK {
		items = append(items, CheckItem{
			ID:       "cpu_virtualization",
			Name:     "CPU 虚拟化状态",
			Category: "CPU 虚拟化",
			Status:   StatusInfo,
			Detail:   "无法读取 CPU 虚拟化状态（WMIC / PowerShell 查询失败）",
			Solution: "可在任务管理器 → 性能 → CPU 中手动查看“虚拟化”是否为“已启用”。",
		})
		return items
	}

	supportStatus := StatusPass
	supportDetail := "CPU 支持硬件虚拟化（Intel VT-x / AMD-V）"
	if !state.Supported {
		supportStatus = StatusDanger
		supportDetail = "CPU 不支持硬件虚拟化，无法使用 Hyper-V / VBS"
	}
	items = append(items, CheckItem{
		ID:       "cpu_vt_support",
		Name:     "CPU 硬件虚拟化支持",
		Category: "CPU 虚拟化",
		Status:   supportStatus,
		Detail:   supportDetail,
	})

	enableStatus := StatusPass
	enableDetail := "BIOS/UEFI 中已启用 CPU 虚拟化"
	enableSolution := ""
	if !state.Enabled {
		enableStatus = StatusWarning
		enableDetail = "CPU 支持虚拟化，但 BIOS/UEFI 中未启用"
		enableSolution = "进入 BIOS/UEFI，开启 Intel VT-x（及 VT-d）或 AMD SVM（及 IOMMU）后重启。"
	}
	items = append(items, CheckItem{
		ID:       "cpu_vt_enabled",
		Name:     "BIOS 虚拟化开关",
		Category: "CPU 虚拟化",
		Status:   enableStatus,
		Detail:   enableDetail,
		Solution: enableSolution,
	})

	return items
}

func queryCPUVirtualization() cpuVirtualizationState {
	if out, err := exec.Command("wmic", "cpu", "get", "VirtualizationFirmwareEnabled,VMMonitorModeExtensions", "/value").Output(); err == nil {
		return parseVirtualizationOutput(string(out))
	}

	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"$c = Get-CimInstance Win32_Processor | Select-Object -First 1; "+
			"'VMMONITORMODEEXTENSIONS=' + $c.VMMonitorModeExtensions + ';VIRTUALIZATIONFIRMWAREENABLED=' + $c.VirtualizationFirmwareEnabled").Output()
	if err != nil {
		return cpuVirtualizationState{}
	}
	return parseVirtualizationOutput(string(out))
}

func parseVirtualizationOutput(out string) cpuVirtualizationState {
	text := strings.ToUpper(out)
	return cpuVirtualizationState{
		Supported: strings.Contains(text, "VMMONITORMODEEXTENSIONS=TRUE"),
		Enabled:   strings.Contains(text, "VIRTUALIZATIONFIRMWAREENABLED=TRUE"),
		OK:        true,
	}
}

// ========== 2. VT-d / IOMMU ==========

func (a *App) checkVTD() []CheckItem {
	var items []CheckItem

	hasDMAR, err := hasFirmwareTable("DMAR")
	switch {
	case err != nil:
		items = append(items, CheckItem{
			ID:       "vtd_dmar",
			Name:     "VT-d / IOMMU 状态",
			Category: "VT-d",
			Status:   StatusInfo,
			Detail:   "读取 ACPI 固件表失败: " + err.Error(),
		})
	case hasDMAR:
		items = append(items, CheckItem{
			ID:       "vtd_dmar",
			Name:     "VT-d / IOMMU 状态",
			Category: "VT-d",
			Status:   StatusPass,
			Detail:   "已检测到 ACPI DMAR 表，平台已启用 VT-d / IOMMU。",
		})
	default:
		items = append(items, CheckItem{
			ID:       "vtd_dmar",
			Name:     "VT-d / IOMMU 状态",
			Category: "VT-d",
			Status:   StatusWarning,
			Detail:   "未检测到 ACPI DMAR 表，VT-d / IOMMU 可能未在 BIOS 中开启，或硬件不支持。",
			Solution: "在 BIOS/UEFI 中开启 Intel VT-d 或 AMD IOMMU。",
		})
	}

	dmaStatus := StatusWarning
	dmaDetail := "未检测到内核 DMA 保护（ Device Guard DMA Protection ）"
	dmaSolution := "在 Windows 安全中心 → 设备安全性 → 核心隔离中开启内存完整性，并启用 DMA 保护。"
	if dmaProtectionEnabled() {
		dmaStatus = StatusPass
		dmaDetail = "Windows 已启用内核 DMA 保护（VBS + DMA Protection）"
		dmaSolution = ""
	}
	items = append(items, CheckItem{
		ID:       "vtd_dma_protection",
		Name:     "内核 DMA 保护",
		Category: "VT-d",
		Status:   dmaStatus,
		Detail:   dmaDetail,
		Solution: dmaSolution,
	})

	return items
}

// ========== 3. 内核隔离 ==========

func (a *App) checkCoreIsolation() []CheckItem {
	var items []CheckItem

	vbs := readRegistryDWORD(`SYSTEM\CurrentControlSet\Control\DeviceGuard`, "EnableVirtualizationBasedSecurity") == 1
	vbsStatus := StatusPass
	vbsDetail := "内核隔离（基于虚拟化的安全 VBS）未启用"
	vbsSolution := ""
	if vbs {
		vbsStatus = StatusWarning
		vbsDetail = "内核隔离（基于虚拟化的安全 VBS）已启用"
		vbsSolution = "如反作弊提示虚拟化冲突，可在 Windows 安全中心 → 设备安全性 → 核心隔离中关闭。"
	}
	items = append(items, CheckItem{
		ID:       "core_isolation",
		Name:     "内核隔离",
		Category: "内核隔离",
		Status:   vbsStatus,
		Detail:   vbsDetail,
		Solution: vbsSolution,
	})

	hvci := readRegistryDWORD(`SYSTEM\CurrentControlSet\Control\DeviceGuard\Scenarios\HypervisorEnforcedCodeIntegrity`, "Enabled") == 1
	hvciStatus := StatusPass
	hvciDetail := "内存完整性（HVCI）未启用"
	hvciSolution := ""
	if hvci {
		hvciStatus = StatusWarning
		hvciDetail = "内存完整性（HVCI）已启用，系统会使用 Hyper-V 管理程序"
		hvciSolution = "如反作弊提示虚拟化冲突，可关闭内存完整性后重启。"
	}
	items = append(items, CheckItem{
		ID:       "memory_integrity",
		Name:     "内存完整性",
		Category: "内核隔离",
		Status:   hvciStatus,
		Detail:   hvciDetail,
		Solution: hvciSolution,
	})

	systemGuard := readRegistryDWORD(`SYSTEM\CurrentControlSet\Control\DeviceGuard\Scenarios\SystemGuard`, "Enabled") == 1
	sgStatus := StatusInfo
	sgDetail := "系统保护（System Guard）未启用"
	if systemGuard {
		sgDetail = "系统保护（System Guard）已启用"
	}
	items = append(items, CheckItem{
		ID:       "system_guard",
		Name:     "系统保护",
		Category: "内核隔离",
		Status:   sgStatus,
		Detail:   sgDetail,
	})

	return items
}

// ========== 4. Hyper-V ==========

func (a *App) checkHyperV() []CheckItem {
	var items []CheckItem

	installed := registryKeyExists(`SOFTWARE\Microsoft\Windows NT\CurrentVersion\Virtualization`)
	installDetail := "未检测到 Hyper-V 安装信息"
	if installed {
		installDetail = "检测到 Hyper-V 功能已安装"
	}
	items = append(items, CheckItem{
		ID:       "hyperv_installed",
		Name:     "Hyper-V 安装状态",
		Category: "Hyper-V",
		Status:   StatusInfo,
		Detail:   installDetail,
	})

	vmmsPath := `SYSTEM\CurrentControlSet\Services\vmms`
	vmmsStart := readRegistryDWORD(vmmsPath, "Start")
	serviceStatus := StatusPass
	serviceDetail := "Hyper-V 虚拟机管理服务（vmms）已禁用或未安装"
	serviceSolution := ""
	if registryKeyExists(vmmsPath) && vmmsStart != 4 {
		serviceStatus = StatusWarning
		serviceDetail = "Hyper-V 虚拟机管理服务（vmms）已启用"
		serviceSolution = "如不需要 Hyper-V，可在“启用或关闭 Windows 功能”中取消 Hyper-V，或使用 bcdedit /set hypervisorlaunchtype off。"
	}
	items = append(items, CheckItem{
		ID:       "hyperv_service",
		Name:     "Hyper-V 服务状态",
		Category: "Hyper-V",
		Status:   serviceStatus,
		Detail:   serviceDetail,
		Solution: serviceSolution,
	})

	launchType := bcdHypervisorLaunchType()
	launchStatus := StatusInfo
	launchDetail := "未找到 hypervisorlaunchtype 配置（通常为系统默认）"
	launchSolution := ""
	switch launchType {
	case "auto":
		launchStatus = StatusWarning
		launchDetail = "系统启动时加载 Hyper-V 管理程序（hypervisorlaunchtype = Auto）"
		launchSolution = "执行 bcdedit /set hypervisorlaunchtype off 后重启。"
	case "off":
		launchStatus = StatusPass
		launchDetail = "系统启动时不加载 Hyper-V 管理程序（hypervisorlaunchtype = Off）"
	}
	items = append(items, CheckItem{
		ID:       "hyperv_launch",
		Name:     "Hyper-V 启动类型",
		Category: "Hyper-V",
		Status:   launchStatus,
		Detail:   launchDetail,
		Solution: launchSolution,
	})

	return items
}

func bcdHypervisorLaunchType() string {
	out, err := exec.Command("bcdedit", "/enum", "{current}").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), "hypervisorlaunchtype") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				return strings.ToLower(fields[1])
			}
		}
	}
	return ""
}

// ========== 辅助函数 ==========

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
)

var (
	procGlobalMemoryStatusEx  = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemFirmwareTable = kernel32.NewProc("GetSystemFirmwareTable")
)

// hasFirmwareTable 检查 ACPI 固件表是否存在（如 DMAR 表示 VT-d / IOMMU）
func hasFirmwareTable(id string) (bool, error) {
	if len(id) != 4 {
		return false, fmt.Errorf("固件表 ID 必须为 4 个字符")
	}
	const acpi = uintptr(0x41435049) // 'ACPI'
	tableID := uintptr(id[0])<<24 | uintptr(id[1])<<16 | uintptr(id[2])<<8 | uintptr(id[3])

	size, _, _ := procGetSystemFirmwareTable.Call(acpi, tableID, 0, 0)
	if size == 0 {
		return false, nil
	}

	buf := make([]byte, size)
	ret, _, callErr := procGetSystemFirmwareTable.Call(acpi, tableID, uintptr(unsafe.Pointer(&buf[0])), size)
	if ret == 0 {
		return false, callErr
	}
	return true, nil
}

// dmaProtectionEnabled 检查 Device Guard 是否要求 DMA 保护（值 2 或 3）
func dmaProtectionEnabled() bool {
	v := readRegistryDWORD(`SYSTEM\CurrentControlSet\Control\DeviceGuard`, "RequirePlatformSecurityFeatures")
	return v == 2 || v == 3
}

func readRegistryDWORD(path, name string) uint64 {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer key.Close()

	value, _, err := key.GetIntegerValue(name)
	if err != nil {
		return 0
	}
	return value
}

func registryKeyExists(path string) bool {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	key.Close()
	return true
}

// getCPUName 从注册表读取 CPU 名称，避免启动 wmic 进程
func getCPUName() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()

	name, _, err := key.GetStringValue("ProcessorNameString")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}

// memoryStatusEx 对应 Windows MEMORYSTATUSEX 结构体
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func getMemoryInfo() (string, error) {
	var memStatus memoryStatusEx
	memStatus.Length = uint32(unsafe.Sizeof(memStatus))
	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memStatus)))
	if ret == 0 {
		return "", err
	}
	totalGB := float64(memStatus.TotalPhys) / (1024 * 1024 * 1024)
	availGB := float64(memStatus.AvailPhys) / (1024 * 1024 * 1024)
	return fmt.Sprintf("%.1f GB (可用 %.1f GB)", totalGB, availGB), nil
}

// getGPUInfo 从注册表读取显卡名称，避免启动 wmic 进程
func getGPUInfo() string {
	const classKey = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, classKey, registry.READ)
	if err != nil {
		return ""
	}
	defer key.Close()

	subKeys, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return ""
	}

	var gpus []string
	seen := make(map[string]bool)
	for _, subKey := range subKeys {
		deviceKey, err := registry.OpenKey(key, subKey, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		name, _, err := deviceKey.GetStringValue("DriverDesc")
		deviceKey.Close()
		if err != nil {
			continue
		}
		name = strings.TrimSpace(name)
		if name != "" && !seen[name] {
			seen[name] = true
			gpus = append(gpus, name)
		}
	}
	return strings.Join(gpus, "; ")
}

// getWindowsVersion 从注册表读取系统版本，避免启动 cmd 进程
func getWindowsVersion() string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return runtime.GOOS
	}
	defer key.Close()

	productName, _, err := key.GetStringValue("ProductName")
	if err != nil || productName == "" {
		return runtime.GOOS
	}
	if displayVersion, _, err := key.GetStringValue("DisplayVersion"); err == nil && displayVersion != "" {
		productName += " " + displayVersion
	}
	if build, _, err := key.GetStringValue("CurrentBuild"); err == nil && build != "" {
		productName += " (Build " + build + ")"
	}
	return productName
}

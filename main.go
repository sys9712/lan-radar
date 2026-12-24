package main

import (
	"embed"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

//go:embed frontend/public/appicon.png
var linuxIcon []byte

func main() {
	// On Linux (especially Wayland/GNOME/KDE), register ~/.local/share/applications/lan-radar.desktop
	// and icon before GTK maps the window so the taskbar/dock displays the custom icon.
	ensureLinuxDesktopEntry(linuxIcon)

	app := NewApp()

	wailsApp := application.New(application.Options{
		Name:        "LAN Radar",
		Description: "跨平台內網網路掃描與網路工具百寶箱",
		Icon:        appIcon,
		Services: []application.Service{
			application.NewService(app),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		Linux: application.LinuxOptions{
			ProgramName: "lan-radar",
		},
	})

	mainWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "LAN Radar — 內網網路掃描與監控",
		Width:            1280,
		Height:           820,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(11, 14, 20),
		URL:              "/",
	})

	miniWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "mini-monitor",
		Title:            "LAN Radar 監控",
		Width:            320,
		Height:           276,
		MinWidth:         280,
		MinHeight:        220,
		Hidden:           true,
		AlwaysOnTop:      false,
		BackgroundColour: application.NewRGB(11, 14, 20),
		URL:              "/#/mini",
	})

	app.attachWindows(wailsApp, mainWin, miniWin)

	tray := wailsApp.SystemTray.New()
	tray.SetIcon(linuxIcon)
	tray.SetTooltip("LAN Radar — 啟動中")
	tray.OnClick(func() {
		app.ToggleMainWindow()
	})

	trayMenu := wailsApp.Menu.New()
	trayMenu.Add("顯示主視窗").OnClick(func(_ *application.Context) {
		app.ShowMainWindow()
	})
	trayMenu.Add("浮動監控小視窗").OnClick(func(_ *application.Context) {
		app.ToggleMiniWindow()
	})
	trayMenu.Add("立即掃描內網").OnClick(func(_ *application.Context) {
		cfg := app.GetConfig()
		if err := app.StartScan(cfg.CIDR, cfg.PortPreset, cfg.CustomPorts); err != nil {
			app.emitEvent("scan:error", err.Error())
		}
	})
	trayMenu.AddSeparator()
	statusItem := trayMenu.Add("外網：檢查中 · 裝置：—")
	statusItem.SetEnabled(false)
	trayMenu.AddSeparator()
	trayMenu.Add("完全結束程式").OnClick(func(_ *application.Context) {
		app.QuitApp()
	})
	tray.SetMenu(trayMenu)

	app.attachTray(tray, statusItem)

	if err := wailsApp.Run(); err != nil {
		println("Error:", err.Error())
	}
}

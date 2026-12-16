package desktop

import (
	_ "embed"
	"io/fs"
	"log/slog"
	"os"
	"runtime"

	"github.com/pavlith/milo/core"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	productName   = "Milo"
	applicationID = "io.github.pavlith.milo.platform"
)

//go:embed icon.png
var appIcon []byte

func Run(assets fs.FS, developmentPluginPackages string) error {
	application.RegisterEvent[int](closeRequestedEvent)
	paths, err := core.UserPaths()
	if err != nil {
		return err
	}
	console := slog.Default()
	host := &Host{developmentPluginPackages: developmentPluginPackages}
	services, err := host.configureModules(paths, console)
	if err != nil {
		return err
	}
	customTitlebar := runtime.GOOS == "linux" && os.Getenv("MILO_NATIVE_TITLEBAR") != "1"
	desktop := application.New(application.Options{
		Name:        productName,
		Description: "Milo desktop platform",
		Icon:        appIcon,
		Logger:      console,
		ShouldQuit:  host.requestClose,
		Linux:       application.LinuxOptions{ApplicationID: applicationID, ProgramName: applicationID},
		Services:    services,
		Flags:       map[string]any{"milo.customTitlebar": customTitlebar},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})
	window := desktop.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "workbench",
		Title:     productName,
		Width:     1200,
		Height:    800,
		MinWidth:  720,
		MinHeight: 480,
		Frameless: customTitlebar,
		URL:       "/",
		Linux:     application.LinuxWindow{Icon: appIcon},
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionCamera: application.PermissionDeny,
		},
	})
	host.window = window
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !host.requestClose() {
			event.Cancel()
		}
	})
	return desktop.Run()
}

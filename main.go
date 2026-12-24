package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/engine/hexo"
	"github.com/alan22333/inkdesk/internal/service"
	"github.com/alan22333/inkdesk/internal/settings"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Events are registered from init with constant arguments so the
	// binding generator can give the frontend typed event data.
	application.RegisterEvent[service.JobLine]("job:line")
	application.RegisterEvent[service.JobDone]("job:done")
}

func main() {
	engine.Register(&hexo.Hexo{})

	store, err := settings.Open("")
	if err != nil {
		// A corrupt settings file must not stop the app: move it aside and
		// start with defaults.
		log.Printf("settings: %v (resetting)", err)
		if dir, derr := settings.DefaultDir(); derr == nil {
			_ = os.Rename(filepath.Join(dir, "settings.json"), filepath.Join(dir, "settings.json.bak"))
			store, err = settings.Open(dir)
		}
		if err != nil {
			log.Fatalf("settings: %v", err)
		}
	}

	core := service.NewCore(store)
	appSvc := service.NewAppService(core)
	postSvc := service.NewPostService(core)
	configSvc := service.NewConfigService(core)
	previewSvc := service.NewPreviewService(core)
	deploySvc := service.NewDeployService(core)
	imageSvc := service.NewImageService(core)

	var app *application.App
	app = application.New(application.Options{
		Name:        "InkDesk",
		Description: "静心写作，从容发布。A calm desktop studio for Hexo blogs.",
		Services: []application.Service{
			application.NewService(appSvc),
			application.NewService(postSvc),
			application.NewService(configSvc),
			application.NewService(previewSvc),
			application.NewService(deploySvc),
			application.NewService(imageSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	core.SetEmitter(func(name string, data any) {
		app.Event.Emit(name, data)
	})
	core.SetDialogHooks(
		func(title string) (string, error) {
			dlg := app.Dialog.OpenFile().
				CanChooseDirectories(true).
				CanChooseFiles(false).
				CanCreateDirectories(false).
				SetTitle(title)
			if w := app.Window.Current(); w != nil {
				dlg.AttachToWindow(w)
			}
			return dlg.PromptForSingleSelection()
		},
		func(title, url string) error {
			if title == "" {
				return app.Browser.OpenURL(url)
			}
			w := app.Window.NewWithOptions(application.WebviewWindowOptions{
				Title:  title,
				Width:  1280,
				Height: 860,
				URL:    url,
				Mac: application.MacWindow{
					TitleBar: application.MacTitleBarDefault,
				},
			})
			w.Show()
			return nil
		},
	)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "InkDesk",
		Width:     1280,
		Height:    820,
		MinWidth:  960,
		MinHeight: 600,
		URL:       "/",
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 40,
			Backdrop:                application.MacBackdropNormal,
		},
		BackgroundColour: application.NewRGB(247, 244, 238),
	})

	app.OnShutdown(func() {
		_ = previewSvc.StopPreview()
	})

	// An optional directory argument opens that site directly, like `code .`.
	if len(os.Args) > 1 {
		if st, serr := os.Stat(os.Args[1]); serr == nil && st.IsDir() {
			if _, oerr := appSvc.OpenSite(os.Args[1]); oerr != nil {
				log.Printf("open site %q: %v", os.Args[1], oerr)
			}
		}
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

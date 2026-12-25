package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/alan22333/inkdesk/internal/engine"
	"github.com/alan22333/inkdesk/internal/engine/astro"
	"github.com/alan22333/inkdesk/internal/engine/docusaurus"
	"github.com/alan22333/inkdesk/internal/engine/eleventy"
	"github.com/alan22333/inkdesk/internal/engine/hexo"
	"github.com/alan22333/inkdesk/internal/engine/hugo"
	"github.com/alan22333/inkdesk/internal/engine/jekyll"
	"github.com/alan22333/inkdesk/internal/engine/vitepress"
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
	application.RegisterEvent[bool]("app:flush")
	application.RegisterEvent[[]string]("files:dropped")
}

func main() {
	engine.Register(&hexo.Hexo{})
	engine.Register(&hugo.Hugo{})
	engine.Register(&jekyll.Jekyll{})
	engine.Register(&docusaurus.Docusaurus{})
	engine.Register(&vitepress.VitePress{})
	engine.Register(&astro.Astro{})
	engine.Register(&eleventy.Eleventy{})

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
	// The window-close and Cmd+Q paths are held back until the frontend has
	// flushed pending edits (the editor autosaves on a short debounce). The
	// frontend answers the "app:flush" event with FinishClose or AbortClose;
	// the timer keeps a dead webview from blocking the quit forever.
	var (
		closeAllowed atomic.Bool
		closeMu      sync.Mutex
		closeTimer   *time.Timer
		closePending bool
		requestClose func()
	)
	app = application.New(application.Options{
		Name:        "InkDesk",
		Description: "静心写作，从容发布。A local-first desktop studio for static blogs (Hexo, Hugo, Jekyll, Docusaurus, VitePress, Astro, Eleventy).",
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
		ShouldQuit: func() bool {
			if closeAllowed.Load() {
				return true
			}
			if requestClose != nil {
				requestClose()
			}
			return false
		},
	})

	service.StartClipServer(core)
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

	requestClose = func() {
		closeMu.Lock()
		if closePending || closeAllowed.Load() {
			closeMu.Unlock()
			return
		}
		closePending = true
		closeTimer = time.AfterFunc(4*time.Second, func() {
			closeMu.Lock()
			if !closePending {
				closeMu.Unlock()
				return
			}
			closePending = false
			closeAllowed.Store(true)
			closeMu.Unlock()
			app.Quit()
		})
		closeMu.Unlock()
		app.Event.Emit("app:flush", true)
	}
	core.SetCloseHooks(requestClose, func() {
		closeMu.Lock()
		if closeTimer != nil {
			closeTimer.Stop()
		}
		closePending = false
		closeAllowed.Store(true)
		closeMu.Unlock()
		app.Quit()
	}, func() {
		closeMu.Lock()
		if closeTimer != nil {
			closeTimer.Stop()
		}
		closePending = false
		closeMu.Unlock()
	})

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:          "InkDesk",
		Width:          1280,
		Height:         820,
		MinWidth:       960,
		MinHeight:      600,
		URL:            "/",
		EnableFileDrop: true,
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 40,
			Backdrop:                application.MacBackdropNormal,
		},
		BackgroundColour: application.NewRGB(247, 244, 238),
	})
	// RegisterHook runs synchronously before Wails' own closing listener, so
	// Cancel() actually keeps the window alive until the flush finishes.
	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if closeAllowed.Load() {
			return
		}
		e.Cancel()
		requestClose()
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

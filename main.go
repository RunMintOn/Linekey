package main

import (
	"embed"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const appName = "Linekey"
const appVersion = "2.3.0"

//go:embed assets/img/caret-tray.png
var icons embed.FS

//go:embed templates/markdown
var documents embed.FS

// Set only by the opt-in e2e build; test windows never touch the desktop.
var automated bool

type desktopApp struct {
	panel    *mygo.Window
	manager  *mygo.Window
	quick    *quickPanel
	editor   *phraseManager
	tray     *mygo.Tray
	previous int32
	quitting bool
}

func main() {
	if automated && os.Getenv("CARET_PROFILE") == "" {
		log.Fatal("CARET_PROFILE is required for native automation")
	}
	profile, err := profileDirectory()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.SetName(displayAppName())
	mygo.App.SetVersion(appVersion)
	mygo.App.SetPath(mygo.PathUserData, profile)
	if !automated && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	vault, err := newVault(profile)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { vault.store.db.Close() }()
	showOnStartup := vault.config["showOnStartup"] == true
	autostart := vault.config["autostart"] == true
	vault.config["showOnStartup"] = false
	if err := vault.saveConfig(); err != nil {
		log.Fatal(err)
	}
	if vault.store.fresh {
		if err := vault.seedExamples(); err != nil {
			log.Fatal(err)
		}
	}
	desktop := &desktopApp{}
	vault.desktop = desktop
	desktop.quick = &quickPanel{
		vault: vault, openManager: func() { desktop.openManager(nil, "") },
		openPermissionGuide: desktop.openInsertionPermissionGuide,
		onChange: func(id any) {
			if desktop.manager != nil {
				desktop.editor.snippetChanged(id)
				desktop.manager.Invalidate()
			}
		},
		hide: func() { desktop.panel.Hide() }, invalidate: func() { desktop.panel.Invalidate() },
		deliver: func(phrase Phrase, content string, done func(error)) {
			// Both waits in paste let the previous app take focus and read the clipboard.
			go func() {
				err := vault.sendSnippet(phrase, content, true)
				mygo.RunOnMain(func() { done(err) })
			}()
		},
	}
	desktop.editor = &phraseManager{vault: vault, group: "all", sort: "Recently edited"}
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if desktop.quick.pasting || !desktop.editor.flush() {
			e.PreventDefault()
			return
		}
		desktop.quitting = true
	})
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.Theme.SetSource(mygo.ThemeSource(vault.text("theme")))
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnSecondInstance(func([]string, string) { desktop.showPanel() })
	if !automated {
		mygo.App.OnActivate(func(visible bool) {
			if !visible {
				desktop.showPanel()
			}
		})
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: displayAppName(), Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			{Label: "Settings…", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				// AppKit can take the menu accelerator before the panel gets the key.
				if desktop.panel != nil && desktop.panel.IsFocused() {
					if desktop.quick.edit == nil && desktop.quick.insertion == nil {
						desktop.quick.manage()
					}
					return
				}
				desktop.openManager(nil, "settings")
			}},
			{Label: "Manage Phrases…", Click: func(*mygo.MenuItem, *mygo.Window) { desktop.openManager(nil, "") }},
			mygo.Separator(), {Role: mygo.RoleServices}, {Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Label: "File", Submenu: []*mygo.MenuItem{{Role: mygo.RoleClose}}},
		{Role: mygo.RoleEditMenu}, {Role: mygo.RoleWindowMenu},
	}))
	mygo.App.WhenReady(func() {
		desktop.panel = mygo.NewWindow(mygo.WindowOptions{
			Title: displayAppName(), Width: 760, Height: 520, Hidden: true, Panel: true,
			Frameless: true, CornerRadius: 12, DisableResize: true, Content: ui.View(desktop.quick.view),
		})
		desktop.panel.OnBlur(func() {
			// Let AppKit finish the focus change before ordering the panel out.
			go mygo.RunOnMain(func() {
				if !desktop.panel.IsFocused() {
					desktop.panel.Hide()
				}
			})
		})
		desktop.panel.OnClose(func(e *mygo.CloseEvent) {
			if desktop.quitting {
				return
			}
			e.PreventDefault()
			if desktop.quick.edit != nil {
				desktop.quick.backFromEdit()
				desktop.panel.Invalidate()
				return
			}
			desktop.panel.Hide()
		})
		if automated {
			desktop.quick.prepareToShow()
			return
		}
		if !mygo.IsDev() && os.Getenv("CARET_PROFILE") == "" && !previewBuild {
			if err := mygo.App.SetOpenAtLogin(autostart); err != nil {
				log.Print(err)
			}
		}
		icon, _ := icons.ReadFile("assets/img/caret-tray.png")
		desktop.tray, err = mygo.NewTray(mygo.TrayOptions{
			ID: "caret", Icon: icon, IconIsTemplate: true, ToolTip: displayAppName() + " — ⌘.",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{Label: "Show/Hide", Click: func(*mygo.MenuItem, *mygo.Window) {
					if desktop.panel.IsVisible() {
						desktop.panel.Hide()
					} else {
						desktop.showPanel()
					}
				}},
				{Label: "Manage Phrases…", Click: func(*mygo.MenuItem, *mygo.Window) { desktop.openManager(nil, "") }},
				{Role: mygo.RoleQuit},
			}),
		})
		if err != nil {
			log.Print(err)
		}
		if err := mygo.GlobalShortcut.Register("Cmd+.", desktop.showPanel); err != nil {
			log.Print(err)
		}
		desktop.panel.OnReadyToShow(func() {
			if showOnStartup && !mygo.App.WasOpenedAtLogin() {
				desktop.showPanel()
			}
		})
		go desktop.offerInsertionPermissionOnStartup()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (d *desktopApp) showPanel() {
	if d.panel == nil || d.quick.pasting {
		return
	}
	pid := frontmostPID()
	if pid != int32(os.Getpid()) {
		d.previous = pid
	}
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := d.panel.Size()
	d.panel.SetPosition(display.WorkArea.X+(display.WorkArea.Width-w)/2, display.WorkArea.Y+(display.WorkArea.Height-h)/2)
	d.quick.prepareToShow()
	d.panel.Show()
	d.panel.Focus()
	d.panel.Invalidate()
}

func (d *desktopApp) openManager(id any, mode string) {
	d.editor.open(id, mode)
	d.panel.Hide()
	if !automated {
		mygo.App.Dock.Show()
	}
	if d.manager == nil {
		d.manager = mygo.NewWindow(mygo.WindowOptions{
			Title: displayAppName() + " — Manager", Width: 1360, Height: 860,
			MinWidth: 1080, MinHeight: 600, Hidden: true, Content: ui.View(d.editor.view),
		})
		d.editor.window = d.manager
		d.manager.OnClose(func(e *mygo.CloseEvent) {
			if d.quitting {
				return
			}
			e.PreventDefault()
			if !d.editor.flush() {
				d.manager.Invalidate()
				return
			}
			d.manager.Hide()
			mygo.App.Dock.Hide()
		})
	}
	if automated {
		return
	}
	// A normal manager joins only the current Space when explicitly summoned.
	moveToCurrentSpace(d.manager)
	d.manager.Show()
	d.manager.Focus()
	d.manager.Invalidate()
}

func displayAppName() string {
	if previewBuild {
		return appName + " Preview"
	}
	return appName
}

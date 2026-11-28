//go:build desktoptest

package main

import (
	"os"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
)

// DesktopState is available only in visible, real-native integration builds.
func (v *Vault) DesktopState() map[string]any {
	lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	var trusted func() bool
	purego.RegisterLibFunc(&trusted, lib, "AXIsProcessTrusted")
	state := map[string]any{"pid": os.Getpid(), "accessibility": trusted()}
	mygo.RunOnMain(func() {
		state["previousPID"] = v.desktop.previous
		state["activationPolicy"] = mygo.App.ActivationPolicy()
		state["shortcutRegistered"] = mygo.GlobalShortcut.IsRegistered("Cmd+.")
		state["openAtLogin"] = mygo.App.OpenAtLogin()
	})
	return state
}

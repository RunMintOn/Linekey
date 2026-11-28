//go:build e2e

package main

import (
	"os"

	_ "github.com/egoist/mygo/plugins/automation"
)

func init() {
	automated = os.Getenv("MYGO_AUTOMATION") != ""
	if automated {
		clipboard := "Original test clipboard"
		readClipboardText = func() string { return clipboard }
		writeClipboard = func(text, html string) error {
			clipboard = text
			return nil
		}
		pasteContent = func(v *Vault, text, html string) error {
			return nil
		}
	}
}

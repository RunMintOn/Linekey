package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

type Vault struct {
	profile string
	config  map[string]any
	store   *Store
	skills  skillIndex
	desktop *desktopApp
}

func newVault(profile string) (*Vault, error) {
	config, err := loadConfig(profile)
	if err != nil {
		return nil, err
	}
	v := &Vault{profile: profile, config: config}
	v.store, err = openStore(v.text("dbPath"))
	return v, err
}

func configStrings(value any) []string {
	switch values := value.(type) {
	case []string:
		return values
	case []any:
		result := make([]string, 0, len(values))
		for _, item := range values {
			if text, ok := item.(string); ok {
				result = append(result, text)
			}
		}
		return result
	default:
		return nil
	}
}

// The clipboard and paste boundaries can be replaced by integration tests.
var readClipboardText = mygo.Clipboard.ReadText
var readClipboard = mygo.Clipboard.Read
var writeClipboard = nativeWriteClipboard
var pasteContent = (*Vault).paste

func nativeWriteClipboard(text, html string) error {
	reps := []transfer.Representation{}
	if html != "" {
		reps = append(reps, transfer.Bytes(transfer.HTML, []byte(html)))
	}
	reps = append(reps, transfer.Bytes(transfer.Text, []byte(text)))
	return mygo.Clipboard.Write(transfer.New(transfer.NewItem(reps...)))
}

func (v *Vault) paste(text, html string) error {
	if err := checkInsertionPermission(); err != nil {
		return err
	}
	// Back up every format: image/file-only clipboards have no text alternative.
	original, err := readClipboard()
	if err != nil {
		return err
	}
	if err := writeClipboard(text, html); err != nil {
		return err
	}
	var delay time.Duration
	mygo.RunOnMain(func() {
		delay = time.Duration(v.pasteDelayMS()) * time.Millisecond
		v.desktop.panel.Hide()
		activateApplication(v.desktop.previous)
	})
	time.Sleep(delay)
	mygo.RunOnMain(func() { err = simulatePaste() })
	time.Sleep(100 * time.Millisecond)
	restoreErr := mygo.Clipboard.Write(original)
	if err != nil {
		mygo.RunOnMain(func() {
			v.desktop.panel.Show()
			v.desktop.panel.Focus()
		})
		return err
	}
	return restoreErr
}

package main

import (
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

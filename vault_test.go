package main

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/transfer"
)

func TestPasteBacksUpNonTextClipboard(t *testing.T) {
	previousRead, previousWrite, previousCheck := readClipboard, writeClipboard, checkInsertionPermission
	t.Cleanup(func() {
		readClipboard, writeClipboard, checkInsertionPermission = previousRead, previousWrite, previousCheck
	})
	checkInsertionPermission = func() error { return nil }
	// Stop before any window, focus, or system clipboard operations.
	stop := errors.New("test: reached phrase write")
	writeClipboard = func(text, html string) error {
		return stop
	}
	for _, format := range []transfer.Format{transfer.PNG, transfer.FileList, transfer.Text} {
		t.Run(string(format), func(t *testing.T) {
			original := transfer.New(transfer.NewItem(transfer.Bytes(format, []byte("original"))))
			readClipboard = func(formats ...transfer.Format) (transfer.Data, error) {
				if len(formats) == 0 {
					formats = original.Formats()
				}
				return original.Materialize(formats)
			}
			if err := (&Vault{}).paste("phrase", ""); !errors.Is(err, stop) {
				t.Fatalf("clipboard format %s blocked insertion: %v", format, err)
			}
		})
	}
}

func TestPasteDoesNotTouchClipboardWithoutPermission(t *testing.T) {
	previousRead, previousCheck := readClipboard, checkInsertionPermission
	t.Cleanup(func() { readClipboard, checkInsertionPermission = previousRead, previousCheck })
	checkInsertionPermission = func() error { return errAccessibility }
	readClipboard = func(...transfer.Format) (transfer.Data, error) {
		t.Fatal("a denied insertion should stop before reading the clipboard")
		return transfer.Data{}, nil
	}
	if err := (&Vault{}).paste("phrase", ""); !errors.Is(err, errAccessibility) {
		t.Fatalf("want an Accessibility error, got %v", err)
	}
}

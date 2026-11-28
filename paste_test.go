package main

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/transfer"
)

type testPasteboard struct {
	data     transfer.Data
	revision int
}

func (b *testPasteboard) replace(data transfer.Data) error {
	b.data = data
	b.revision++
	return nil
}

func (b *testPasteboard) port() pasteboard {
	return pasteboard{
		revision: func() int { return b.revision },
		read:     func() (transfer.Data, error) { return b.data, nil },
		write:    b.replace,
	}
}

func TestPasteRestoresImageAndFileClipboardItems(t *testing.T) {
	b := &testPasteboard{data: transfer.New(
		transfer.NewItem(transfer.Bytes(transfer.PNG, []byte("image bytes"))),
		transfer.NewItem(transfer.Bytes(transfer.FileList, []byte("file:///tmp/sample"))),
	)}
	restore, err := b.port().dispatch(transfer.TextData("snippet"), func() bool { return true }, func() error {
		if text, _ := b.data.Read(transfer.Text); string(text) != "snippet" {
			t.Fatalf("destination read %q instead of the snippet", text)
		}
		return nil
	})
	if err != nil || restore == nil {
		t.Fatalf("paste did not prepare restoration: %v", err)
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	items := b.data.Items()
	if len(items) != 2 {
		t.Fatalf("restored %d clipboard items, want image and file", len(items))
	}
	image, _ := items[0].Read(transfer.PNG)
	file, _ := items[1].Read(transfer.FileList)
	if string(image) != "image bytes" || string(file) != "file:///tmp/sample" {
		t.Fatalf("restored image %q and file %q", image, file)
	}
}

func TestPasteDoesNotRestoreOverNewClipboardContent(t *testing.T) {
	b := &testPasteboard{data: transfer.TextData("original")}
	restore, err := b.port().dispatch(transfer.TextData("snippet"), func() bool { return true }, func() error { return nil })
	if err != nil || restore == nil {
		t.Fatalf("paste did not prepare restoration: %v", err)
	}
	b.replace(transfer.TextData("copied while pasting"))
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	if text, _ := b.data.Read(transfer.Text); string(text) != "copied while pasting" {
		t.Fatalf("paste overwrote a newer copy with %q", text)
	}
}

func TestPasteChecksTargetAgainAfterClipboardRead(t *testing.T) {
	b := &testPasteboard{data: transfer.TextData("original")}
	board := b.port()
	active := true
	board.read = func() (transfer.Data, error) {
		active = false
		return b.data, nil
	}
	_, err := board.dispatch(transfer.TextData("snippet"), func() bool { return active }, func() error {
		t.Fatal("paste was sent after the target lost focus")
		return nil
	})
	if !errors.Is(err, errPasteTarget) || b.revision != 0 {
		t.Fatalf("want cancellation before changing the clipboard, got revision %d and %v", b.revision, err)
	}
}

func TestPasteDoesNotTouchDesktopWithoutPermission(t *testing.T) {
	previous := checkInsertionPermission
	t.Cleanup(func() { checkInsertionPermission = previous })
	checkInsertionPermission = func() error { return errAccessibility }
	if err := (&Vault{}).paste("snippet", ""); !errors.Is(err, errAccessibility) {
		t.Fatalf("want an Accessibility error, got %v", err)
	}
}

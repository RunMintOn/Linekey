package main

import (
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

const (
	// A clipboard access can also come from an observer. Keep a minimum
	// window for the destination even if a provider was queried immediately.
	pasteRestoreMin = 180 * time.Millisecond
	pasteRestoreMax = 400 * time.Millisecond
	pasteReadGrace  = 40 * time.Millisecond
)

var errPasteTarget = errors.New("Paste target changed. Reopen the panel from the destination app.")
var errPasteClipboard = errors.New("Clipboard changed. Try inserting again.")

type pasteboard struct {
	revision func() int
	read     func() (transfer.Data, error)
	write    func(transfer.Data) error
}

var systemPasteboard = pasteboard{
	revision: clipboardRevision,
	read:     func() (transfer.Data, error) { return mygo.Clipboard.Read() },
	write: func(data transfer.Data) error {
		// Snippets are temporarily on the local clipboard only.
		return mygo.Clipboard.Write(data, mygo.ClipboardOptions{Concealed: true})
	},
}

// dispatch runs on the main thread. The paste payload replaces the clipboard
// just before posting, and is restored only while it still owns the clipboard.
func (b pasteboard) dispatch(payload transfer.Data, active func() bool, post func() error) (func() error, error) {
	if !active() {
		return nil, errPasteTarget
	}
	revision := b.revision()
	original, err := b.read()
	if err != nil {
		return nil, err
	}
	if !active() {
		return nil, errPasteTarget
	}
	if b.revision() != revision {
		return nil, errPasteClipboard
	}
	if err := b.write(payload); err != nil {
		return nil, err
	}
	owned := b.revision()
	restore := func() error {
		if b.revision() == owned {
			return b.write(original)
		}
		return nil
	}
	if !active() {
		return restore, errPasteTarget
	}
	if b.revision() != owned {
		return nil, errPasteClipboard
	}
	return restore, post()
}

func pastePayload(text, html string, read chan<- time.Time) transfer.Data {
	rep := func(format transfer.Format, value string) transfer.Representation {
		return transfer.Lazy(format, func() ([]byte, error) {
			data := []byte(value)
			select {
			case read <- time.Now():
			default:
			}
			return data, nil
		})
	}
	plain := rep(transfer.Text, text)
	if html == "" {
		return transfer.New(transfer.NewItem(plain))
	}
	return transfer.New(transfer.NewItem(rep(transfer.HTML, html), plain))
}

func waitForPasteRead(posted time.Time, read <-chan time.Time) {
	deadline := posted.Add(pasteRestoreMax)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	for {
		select {
		case requested := <-read:
			if requested.Before(posted) {
				continue
			}
			// Leave time for the app to fetch any other formats.
			hold := min(pasteRestoreMax, max(pasteRestoreMin, requested.Sub(posted)+pasteReadGrace))
			time.Sleep(time.Until(posted.Add(hold)))
			return
		case <-timer.C:
			return
		}
	}
}

func (v *Vault) paste(text, html string) error {
	if err := checkInsertionPermission(); err != nil {
		return err
	}
	d := v.desktop
	var pid int32
	var delay time.Duration
	var err error
	mygo.RunOnMain(func() {
		pid = d.previous
		if pid <= 0 || !d.panel.IsFocused() || frontmostPID() != pid {
			err = errPasteTarget
			return
		}
		delay = time.Duration(v.pasteDelayMS()) * time.Millisecond
		d.panel.Hide()
	})
	if err != nil {
		return err
	}
	time.Sleep(delay)

	read := make(chan time.Time, 1)
	payload := pastePayload(text, html, read)
	var restore func() error
	var posted time.Time
	mygo.RunOnMain(func() {
		restore, err = systemPasteboard.dispatch(payload,
			func() bool { return frontmostPID() == pid && !d.panel.IsFocused() },
			func() error {
				posted = time.Now()
				return simulatePaste(pid)
			})
	})
	if restore != nil {
		if err == nil {
			waitForPasteRead(posted, read)
		}
		mygo.RunOnMain(func() {
			if err := restore(); err != nil {
				// An event already posted must not be offered for retry.
				log.Printf("restoring clipboard after paste: %v", err)
			}
		})
	}
	if errors.Is(err, mygo.ErrClipboardChanged) {
		return errPasteClipboard
	}
	return err
}

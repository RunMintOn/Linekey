package main

import (
	"context"
	"errors"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
)

var errAccessibility = errors.New("Grant Accessibility in System Settings to paste into other applications")

var checkInsertionPermission = func() error {
	status, err := permissionflow.Check(permissionflow.Accessibility)
	if err != nil {
		return err
	}
	switch status {
	case permissionflow.Granted:
		return nil
	case permissionflow.Denied, permissionflow.NotDetermined:
		return errAccessibility
	default:
		return errors.New("could not determine Accessibility permission")
	}
}

func offerInsertionPermission(check func() error, ask func() (bool, error), guide func() error) error {
	if err := check(); !errors.Is(err, errAccessibility) {
		return err
	}
	open, err := ask()
	if err != nil || !open {
		return err
	}
	return guide()
}

func askForInsertionPermission() (bool, error) {
	reply, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:         mygo.MessageInfo,
		Message:      "Allow pasting into other apps",
		Detail:       "macOS requires Accessibility permission to paste snippets into other apps. Open System Settings to turn it on. You can still search and copy snippets if you choose Not Now.",
		Buttons:      []string{"Open System Settings", "Not Now"},
		CancelButton: 1,
	})
	return reply.Button == 0, err
}

func (d *desktopApp) guideInsertionPermission() error {
	// The native guide opens Accessibility and lets the user drag this exact app into its list.
	status, err := permissionflow.Guide(context.Background(), permissionflow.Accessibility, permissionflow.GuideOptions{})
	if err != nil {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageWarning,
			Message: "Couldn’t open Accessibility settings",
			Detail:  "Open System Settings → Privacy & Security → Accessibility, then enable this app.",
		})
	}
	if status == permissionflow.Granted {
		mygo.RunOnMain(func() {
			if d.quick.needsAccessibility() {
				d.quick.feedback(nil, "")
				d.panel.Invalidate()
			}
		})
	}
	return err
}

func (d *desktopApp) offerInsertionPermissionOnStartup() {
	if err := offerInsertionPermission(checkInsertionPermission, askForInsertionPermission, d.guideInsertionPermission); err != nil {
		log.Printf("checking insertion permission at startup: %v", err)
	}
}

func (d *desktopApp) openInsertionPermissionGuide() {
	go func() {
		if err := d.guideInsertionPermission(); err != nil {
			log.Print(err)
		}
	}()
}

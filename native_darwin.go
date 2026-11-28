package main

import (
	"errors"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

func frontmostPID() int32 {
	workspace := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
	app := workspace.Send(objc.RegisterName("frontmostApplication"))
	return objc.Send[int32](app, objc.RegisterName("processIdentifier"))
}

func clipboardRevision() int {
	board := objc.ID(objc.GetClass("NSPasteboard")).Send(objc.RegisterName("generalPasteboard"))
	return objc.Send[int](board, objc.RegisterName("changeCount"))
}

func moveToCurrentSpace(win *mygo.Window) {
	native := objc.ID(win.NativeHandle())
	behavior := objc.Send[uint64](native, objc.RegisterName("collectionBehavior"))
	native.Send(objc.RegisterName("setCollectionBehavior:"), behavior|uint64(1<<1))
	win.Show()
	native.Send(objc.RegisterName("setCollectionBehavior:"), behavior)
}

var pasteAPI struct {
	once    sync.Once
	err     error
	create  func(uintptr, uint16, bool) uintptr
	flags   func(uintptr, uint64)
	canPost func() bool
	post    func(int32, uintptr)
	release func(uintptr)
}

func simulatePaste(pid int32) error {
	pasteAPI.once.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		pasteAPI.err = err
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&pasteAPI.create, lib, "CGEventCreateKeyboardEvent")
		purego.RegisterLibFunc(&pasteAPI.flags, lib, "CGEventSetFlags")
		purego.RegisterLibFunc(&pasteAPI.canPost, lib, "CGPreflightPostEventAccess")
		purego.RegisterLibFunc(&pasteAPI.post, lib, "CGEventPostToPid")
		purego.RegisterLibFunc(&pasteAPI.release, lib, "CFRelease")
	})
	if pasteAPI.err != nil {
		return pasteAPI.err
	}
	if !pasteAPI.canPost() {
		return errAccessibility
	}
	// Allocate both events before posting, so an allocation failure never
	// leaves a key-down without the corresponding key-up.
	down := pasteAPI.create(0, 9, true) // macOS virtual key 9 is V.
	if down == 0 {
		return errors.New("Couldn’t create the paste shortcut. Try inserting again.")
	}
	defer pasteAPI.release(down)
	up := pasteAPI.create(0, 9, false)
	if up == 0 {
		return errors.New("Couldn’t create the paste shortcut. Try inserting again.")
	}
	defer pasteAPI.release(up)
	pasteAPI.flags(down, 1<<20) // Command
	pasteAPI.flags(up, 1<<20)
	pasteAPI.post(pid, down)
	pasteAPI.post(pid, up)
	return nil
}

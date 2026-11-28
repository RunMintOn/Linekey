package main

import (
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

func activateApplication(pid int32) {
	app := objc.ID(objc.GetClass("NSRunningApplication")).Send(objc.RegisterName("runningApplicationWithProcessIdentifier:"), pid)
	app.Send(objc.RegisterName("activateWithOptions:"), uint64(2))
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
	post    func(uint32, uintptr)
	release func(uintptr)
}

func simulatePaste() error {
	pasteAPI.once.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/ApplicationServices.framework/ApplicationServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		pasteAPI.err = err
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&pasteAPI.create, lib, "CGEventCreateKeyboardEvent")
		purego.RegisterLibFunc(&pasteAPI.flags, lib, "CGEventSetFlags")
		purego.RegisterLibFunc(&pasteAPI.post, lib, "CGEventPost")
		purego.RegisterLibFunc(&pasteAPI.release, lib, "CFRelease")
	})
	if pasteAPI.err != nil {
		return pasteAPI.err
	}
	for _, down := range []bool{true, false} {
		event := pasteAPI.create(0, 9, down) // macOS virtual key 9 is V.
		pasteAPI.flags(event, 1<<20)         // Command
		pasteAPI.post(0, event)
		pasteAPI.release(event)
	}
	return nil
}

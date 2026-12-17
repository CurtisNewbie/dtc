package main

/*
#cgo darwin LDFLAGS: -framework AppKit
void registerTerminationHook(void);
*/
import "C"

import "sync"

var (
	quitHookMu sync.Mutex
	quitHook   func()
)

func setQuitHook(fn func()) {
	quitHookMu.Lock()
	quitHook = fn
	quitHookMu.Unlock()
}

func registerTerminationHook() {
	C.registerTerminationHook()
}

//export ticketboxOnWillTerminate
func ticketboxOnWillTerminate() {
	quitHookMu.Lock()
	fn := quitHook
	quitHookMu.Unlock()
	if fn != nil {
		fn()
	}
}

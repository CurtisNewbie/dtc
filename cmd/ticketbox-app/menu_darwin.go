package main

/*
#cgo darwin LDFLAGS: -framework AppKit
#include <stdlib.h>
void ticketboxInstallMainMenu(void);
void ticketboxAddEditMenuItem(const char *title, const char *selector, const char *key, unsigned long modifiers);
void ticketboxAddEditMenuSeparator(void);
*/
import "C"

import "unsafe"

const (
	appKitModifierShift   = 1 << 17
	appKitModifierCommand = 1 << 20
)

type menuItem struct {
	title     string
	selector  string
	key       string
	modifiers uint
	separator bool
}

func standardEditMenuItems() []menuItem {
	return []menuItem{
		{title: "Undo", selector: "undo:", key: "z", modifiers: appKitModifierCommand},
		{title: "Redo", selector: "redo:", key: "z", modifiers: appKitModifierCommand | appKitModifierShift},
		{separator: true},
		{title: "Cut", selector: "cut:", key: "x", modifiers: appKitModifierCommand},
		{title: "Copy", selector: "copy:", key: "c", modifiers: appKitModifierCommand},
		{title: "Paste", selector: "paste:", key: "v", modifiers: appKitModifierCommand},
		{title: "Select All", selector: "selectAll:", key: "a", modifiers: appKitModifierCommand},
	}
}

func installEditMenu() {
	C.ticketboxInstallMainMenu()
	for _, item := range standardEditMenuItems() {
		if item.separator {
			C.ticketboxAddEditMenuSeparator()
			continue
		}
		title := C.CString(item.title)
		selector := C.CString(item.selector)
		key := C.CString(item.key)
		C.ticketboxAddEditMenuItem(title, selector, key, C.ulong(item.modifiers))
		C.free(unsafe.Pointer(title))
		C.free(unsafe.Pointer(selector))
		C.free(unsafe.Pointer(key))
	}
}

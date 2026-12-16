// Seam: desktop app standard Edit menu contract — pure Go menu item definitions consumed by the native AppKit menu builder.
package main

import "testing"

func TestStandardEditMenuItems(t *testing.T) {
	want := []menuItem{
		{title: "Undo", selector: "undo:", key: "z", modifiers: 1 << 20},
		{title: "Redo", selector: "redo:", key: "z", modifiers: (1 << 20) | (1 << 17)},
		{separator: true},
		{title: "Cut", selector: "cut:", key: "x", modifiers: 1 << 20},
		{title: "Copy", selector: "copy:", key: "c", modifiers: 1 << 20},
		{title: "Paste", selector: "paste:", key: "v", modifiers: 1 << 20},
		{title: "Select All", selector: "selectAll:", key: "a", modifiers: 1 << 20},
	}
	got := standardEditMenuItems()
	if len(got) != len(want) {
		t.Fatalf("standardEditMenuItems() returned %d items, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

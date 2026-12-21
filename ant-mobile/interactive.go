package antmobile

import "github.com/egoist/mygo/ui"

// makeClickable gives an element that already has a click callback the keyboard
// and assistive-technology contract of a button. MyGo's own activation path
// handles Enter and Space (Space clicks on release, once; key repeats do not
// click again), so this helper only marks the element focusable and button-like
// and attaches OnClick; it must not add an OnKey handler.
//
// name is the accessible name. When name is empty only the pointer OnClick is
// attached: an unnamed element is never promoted to a focusable RoleButton.
func makeClickable(el ui.Element, name string, fn func()) ui.Element {
	if fn == nil {
		return el
	}
	if name == "" {
		return el.OnClick(fn)
	}
	return el.Label(name).Focusable().Role(ui.RoleButton).OnClick(fn)
}

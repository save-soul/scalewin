package scalewin

import "github.com/lxn/win"

func getDPI(hwnd win.HWND) uint32 {
	return win.GetDpiForWindow(hwnd)
}

func getDesktopWindow() win.HWND {
	return win.GetDesktopWindow()
}

func getHWND() win.HWND {
	hwnd := win.GetForegroundWindow()
	return hwnd
}

func getMainDPI() int {
	return int(getDPI(getHWND()))
}

func Scale(displayId ...int) (f float64) {
	if len(displayId) > 0 && displayId[0] != -1 {
		if displayId[0] >= 0 {
			dpi := getDPI(win.HWND(displayId[0]))
			f = float64(dpi) / 96.0
		}

		if displayId[0] == -1 {
			f = float64(getDPI(getDesktopWindow())) / 96.0
		}
	} else {
		f = float64(getMainDPI()) / 96.0
	}

	if f == 0.0 {
		f = 1.0
	}
	return f
}

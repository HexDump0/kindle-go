package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/mattn/go-gtk/gdk"
	"github.com/mattn/go-gtk/glib"
	"github.com/mattn/go-gtk/gtk"
	"github.com/mattn/go-gtk/pango"
)

const (
	appID      = "org.kindlemodding.kindle-go"
	appVersion = "v0.1.0"
)

func kindleWindowTitle() string {
	return fmt.Sprintf("L:A_N:application_ID:%s_PC:T", appID)
}

func isKindle() bool {
	return runtime.GOARCH == "arm"
}

func main() {
	gtk.Init(&os.Args)

	window := gtk.NewWindow(gtk.WINDOW_TOPLEVEL)
	if isKindle() {
		window.SetTitle(kindleWindowTitle())
	} else {
		window.SetTitle("Kindle Go App")
	}
	window.SetDefaultSize(600, 800)
	window.Connect("destroy", func() {
		gtk.MainQuit()
	})

	vbox := gtk.NewVBox(false, 8)
	vbox.SetBorderWidth(16)

	label := gtk.NewLabel("Hello from Kindle Go!")
	label.ModifyFontEasy("Sans 24")
	vbox.PackStart(label, false, false, 0)

	sublabel := gtk.NewLabel(fmt.Sprintf("Version: %s | Arch: %s/%s", appVersion, runtime.GOOS, runtime.GOARCH))
	vbox.PackStart(sublabel, false, false, 0)

	button := gtk.NewButtonWithLabel("Click me")
	clickCount := 0
	button.Clicked(func() {
		clickCount++
		label.SetText(fmt.Sprintf("Clicked %d times!", clickCount))
	})
	vbox.PackStart(button, false, false, 0)

	drawingArea := gtk.NewDrawingArea()
	drawingArea.SetSizeRequest(400, 300)
	drawingArea.Connect("expose-event", func() {
		painter := drawingArea.GetWindow().GetDrawable()
		gc := gdk.NewGC(painter)
		gc.SetRgbFgColor(gdk.NewColor("black"))
		painter.DrawRectangle(gc, true, 10, 10, 380, 280)
		gc.SetRgbFgColor(gdk.NewColor("white"))
		painter.DrawRectangle(gc, true, 12, 12, 376, 276)
		gc.SetRgbFgColor(gdk.NewColor("black"))

		context := drawingArea.GetPangoContext()
		layout := pango.NewLayout(context)
		layout.SetText("E-Ink Ready!")
		painter.DrawLayout(gc, 50, 50, layout)
	})
	vbox.PackStart(drawingArea, true, true, 0)

	window.Add(vbox)
	window.ShowAll()

	gtk.Main()
}

func init() {
	runtime.LockOSThread()
	_ = glib.NewMainContext()
}

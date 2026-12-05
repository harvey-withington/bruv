package bridge

import (
	"context"

	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

// wailsFrame is the app's window, once Wails has started it.
type wailsFrame struct {
	ctx context.Context
}

func (f wailsFrame) size() (int, int)     { return wails.WindowGetSize(f.ctx) }
func (f wailsFrame) position() (int, int) { return wails.WindowGetPosition(f.ctx) }
func (f wailsFrame) maximised() bool      { return wails.WindowIsMaximised(f.ctx) }
func (f wailsFrame) minimised() bool      { return wails.WindowIsMinimised(f.ctx) }
func (f wailsFrame) setSize(w, h int)     { wails.WindowSetSize(f.ctx, w, h) }
func (f wailsFrame) setPosition(x, y int) { wails.WindowSetPosition(f.ctx, x, y) }
func (f wailsFrame) maximise()            { wails.WindowMaximise(f.ctx) }
func (f wailsFrame) show()                { wails.WindowShow(f.ctx) }
func (f wailsFrame) hide()                { wails.WindowHide(f.ctx) }
func (f wailsFrame) quit()                { wails.Quit(f.ctx) }
func (f wailsFrame) folder(title string) (string, error) {
	return wails.OpenDirectoryDialog(f.ctx, wails.OpenDialogOptions{Title: title, CanCreateDirectories: true})
}

// raise brings the window back in front: from the tray, or when the app
// is started a second time.
func (f wailsFrame) raise() {
	wails.WindowShow(f.ctx)
	wails.WindowUnminimise(f.ctx)
}

func (f wailsFrame) screens() []extent {
	all, err := wails.ScreenGetAll(f.ctx)
	if err != nil {
		return nil
	}
	out := make([]extent, 0, len(all))
	for _, screen := range all {
		out = append(out, extent{width: screen.Size.Width, height: screen.Size.Height})
	}
	return out
}

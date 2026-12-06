//go:build windows

package pairwin

import (
	"context"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/harvey-withington/bruv/app/internal/devices"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")

	procRegisterClassEx   = user32.NewProc("RegisterClassExW")
	procCreateWindowEx    = user32.NewProc("CreateWindowExW")
	procDefWindowProc     = user32.NewProc("DefWindowProcW")
	procGetMessage        = user32.NewProc("GetMessageW")
	procTranslateMessage  = user32.NewProc("TranslateMessage")
	procDispatchMessage   = user32.NewProc("DispatchMessageW")
	procIsDialogMessage   = user32.NewProc("IsDialogMessageW")
	procPostMessage       = user32.NewProc("PostMessageW")
	procPostQuitMessage   = user32.NewProc("PostQuitMessage")
	procSendMessage       = user32.NewProc("SendMessageW")
	procSetWindowText     = user32.NewProc("SetWindowTextW")
	procGetWindowText     = user32.NewProc("GetWindowTextW")
	procGetWindowTextLen  = user32.NewProc("GetWindowTextLengthW")
	procEnableWindow      = user32.NewProc("EnableWindow")
	procShowWindow        = user32.NewProc("ShowWindow")
	procBeginPaint        = user32.NewProc("BeginPaint")
	procEndPaint          = user32.NewProc("EndPaint")
	procFillRect          = user32.NewProc("FillRect")
	procInvalidateRect    = user32.NewProc("InvalidateRect")
	procDestroyWindow     = user32.NewProc("DestroyWindow")
	procFindWindow        = user32.NewProc("FindWindowW")
	procSetForeground     = user32.NewProc("SetForegroundWindow")
	procGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	procLoadCursor        = user32.NewProc("LoadCursorW")
	procSetProcessDPIAwar = user32.NewProc("SetProcessDPIAware")
	procGetDC             = user32.NewProc("GetDC")
	procReleaseDC         = user32.NewProc("ReleaseDC")
	procAdjustWindowRect  = user32.NewProc("AdjustWindowRectEx")
	procCreateFont        = gdi32.NewProc("CreateFontW")
	procGetDeviceCaps     = gdi32.NewProc("GetDeviceCaps")
	procGetStockObject    = gdi32.NewProc("GetStockObject")
)

const (
	className = "BRUV2PairWindow"

	wsOverlapped  = 0x00000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
	wsVScroll     = 0x00200000

	wsExControlParent = 0x00010000
	wsExClientEdge    = 0x00000200

	bsDefPushButton = 0x1
	bsAutoCheckBox  = 0x3
	cbsDropDown     = 0x2
	cbsAutoHScroll  = 0x40
	esAutoHScroll   = 0x80
	esReadOnly      = 0x800
	ssCenter        = 0x1

	wmDestroy  = 0x0002
	wmPaint    = 0x000F
	wmClose    = 0x0010
	wmSetFont  = 0x0030
	wmCommand  = 0x0111
	wmApp      = 0x8000
	bmGetCheck = 0x00F0
	bmSetCheck = 0x00F1
	cbAdd      = 0x0143
	cbReset    = 0x014B

	swHide = 0
	swShow = 5

	colorBtnFace = 15
	whiteBrush   = 0
	blackBrush   = 4
	logPixelsY   = 90
	idcArrow     = 32512
	smCXScreen   = 0
	smCYScreen   = 1
	cwUseDefault = 0x80000000

	// Show code answers Enter, and Close Esc, as a dialog's OK and Cancel.
	idShow     = 1
	idClose    = 2
	idAddress  = 10
	idRemember = 11
	idAllow    = 12
	idDeny     = 13
)

// The window's layout, in pixels at 96 DPI.
const (
	clientWidth  = 440
	clientHeight = 552
	qrTop        = 96
	qrSize       = 232
)

type rect struct{ Left, Top, Right, Bottom int32 }

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
	private uint32
}

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSm     uintptr
}

type paintStruct struct {
	hdc        uintptr
	erase      int32
	paint      rect
	restore    int32
	incUpdate  int32
	rgbReserve [32]byte
}

// window is the pairing window. There is one at a time in a process (and
// FindWindow keeps it to one on the computer), so the window procedure
// finds it in current.
type window struct {
	hwnd                                                    uintptr
	address, remember, show, link, orType, codeText, status uintptr
	allow, deny                                             uintptr
	dpi                                                     int
	events                                                  chan Event

	mu    sync.Mutex
	queue []func()
	qr    [][]bool
}

var (
	current     *window
	registerOne sync.Once
	registerErr error
	wndProcPtr  = syscall.NewCallback(wndProc)
)

// Open shows the pairing window for the installed BRUV Server and
// returns once it is closed. With one already open it is brought to the
// front instead.
func Open() error { return OpenAt("") }

// OpenAt is Open for the server at url; "" is the installed one.
func OpenAt(url string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	class := utf16(className)
	if existing, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(class)), 0); existing != 0 {
		procSetForeground.Call(existing)
		return nil
	}
	procSetProcessDPIAwar.Call()
	instance, err := moduleHandle()
	if err != nil {
		return err
	}
	if err := register(instance, class); err != nil {
		return err
	}

	w := &window{events: make(chan Event, 16), dpi: systemDPI()}
	current = w
	defer func() { current = nil }()
	if err := w.create(instance, class); err != nil {
		return err
	}

	f := &flow{view: w, connect: connectConsole(url), events: w.events, now: time.Now, patience: time.Minute}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f.run(ctx)
	}()

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if handled, _, _ := procIsDialogMessage.Call(w.hwnd, uintptr(unsafe.Pointer(&m))); handled != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	// The flow closes the code it showed; it is given a moment to.
	w.send(Event{Kind: Closed})
	select {
	case <-done:
	case <-time.After(6 * time.Second):
	}
	return nil
}

func register(instance uintptr, class *uint16) error {
	registerOne.Do(func() {
		cursor, _, _ := procLoadCursor.Call(0, idcArrow)
		wc := wndClassEx{
			wndProc:    wndProcPtr,
			instance:   instance,
			cursor:     cursor,
			background: colorBtnFace + 1,
			className:  class,
		}
		wc.size = uint32(unsafe.Sizeof(wc))
		if r, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
			registerErr = err
		}
	})
	return registerErr
}

func moduleHandle() (uintptr, error) {
	var h windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &h); err != nil {
		return 0, err
	}
	return uintptr(h), nil
}

func systemDPI() int {
	dc, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, dc)
	if dpi, _, _ := procGetDeviceCaps.Call(dc, logPixelsY); dpi > 0 {
		return int(dpi)
	}
	return 96
}

// px is a length at 96 DPI on this screen.
func (w *window) px(n int) uintptr { return uintptr(n * w.dpi / 96) }

func (w *window) create(instance uintptr, class *uint16) error {
	style := uintptr(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	r := rect{Right: int32(w.px(clientWidth)), Bottom: int32(w.px(clientHeight))}
	procAdjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), style, 0, wsExControlParent)
	width, height := uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top)
	sw, _, _ := procGetSystemMetrics.Call(smCXScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCYScreen)
	x, y := uintptr(cwUseDefault), uintptr(cwUseDefault)
	if sw > width && sh > height {
		x, y = (sw-width)/2, (sh-height)/2
	}
	hwnd, _, err := procCreateWindowEx.Call(wsExControlParent, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16(title))),
		style, x, y, width, height, 0, 0, instance, 0)
	if hwnd == 0 {
		return err
	}
	w.hwnd = hwnd

	text := w.font(9, 400, "Segoe UI")
	big := w.font(20, 700, "Consolas")
	child := func(class, label string, style, exStyle uintptr, id, x, y, cx, cy int, font uintptr) uintptr {
		h, _, _ := procCreateWindowEx.Call(exStyle, uintptr(unsafe.Pointer(utf16(class))), uintptr(unsafe.Pointer(utf16(label))),
			wsChild|wsVisible|style, w.px(x), w.px(y), w.px(cx), w.px(cy), hwnd, uintptr(id), instance, 0)
		procSendMessage.Call(h, wmSetFont, font, 1)
		return h
	}
	child("STATIC", labelAddress, 0, 0, 0, 16, 14, 408, 18, text)
	w.address = child("COMBOBOX", "", cbsDropDown|cbsAutoHScroll|wsVScroll|wsTabStop, 0, idAddress, 16, 34, 300, 160, text)
	w.show = child("BUTTON", labelShow, bsDefPushButton|wsTabStop, 0, idShow, 324, 33, 100, 26, text)
	w.remember = child("BUTTON", labelRemember, bsAutoCheckBox|wsTabStop, 0, idRemember, 16, 66, 300, 20, text)
	w.link = child("EDIT", "", esReadOnly|esAutoHScroll|wsTabStop, wsExClientEdge, 0, 16, 336, 408, 22, text)
	w.orType = child("STATIC", "", 0, 0, 0, 16, 366, 408, 34, text)
	w.codeText = child("STATIC", "", ssCenter, 0, 0, 16, 402, 408, 40, big)
	w.status = child("STATIC", "", 0, 0, 0, 16, 450, 408, 52, text)
	w.allow = child("BUTTON", labelAllow, wsTabStop, 0, idAllow, 16, 512, 100, 28, text)
	w.deny = child("BUTTON", labelDeny, wsTabStop, 0, idDeny, 124, 512, 100, 28, text)
	child("BUTTON", labelClose, wsTabStop, 0, idClose, 324, 512, 100, 28, text)
	w.visible(w.link, false)
	w.visible(w.allow, false)
	w.visible(w.deny, false)

	procShowWindow.Call(hwnd, swShow)
	procSetForeground.Call(hwnd)
	return nil
}

// font is a font of points size and weight, for this screen.
func (w *window) font(points, weight int, face string) uintptr {
	h, _, _ := procCreateFont.Call(uintptr(-int32(points*w.dpi/72)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16(face))))
	return h
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	w := current
	if w == nil || w.hwnd != hwnd {
		r, _, _ := procDefWindowProc.Call(hwnd, message, wParam, lParam)
		return r
	}
	switch message {
	case wmCommand:
		if wParam>>16 == 0 { // BN_CLICKED
			w.clicked(int(wParam & 0xFFFF))
		}
		return 0
	case wmPaint:
		w.paint()
		return 0
	case wmApp:
		w.runQueued()
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, message, wParam, lParam)
	return r
}

func (w *window) clicked(id int) {
	switch id {
	case idShow:
		checked, _, _ := procSendMessage.Call(w.remember, bmGetCheck, 0, 0)
		w.send(Event{Kind: ShowCode, Address: textOf(w.address), Remember: checked == 1})
	case idAllow:
		w.send(Event{Kind: Allow})
	case idDeny:
		w.send(Event{Kind: Deny})
	case idClose:
		procDestroyWindow.Call(w.hwnd)
	}
}

// send hands the flow an event; the window never waits on it.
func (w *window) send(e Event) {
	select {
	case w.events <- e:
	default:
	}
}

// paint draws the QR code, black on white, as large as fits whole.
func (w *window) paint() {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer procEndPaint.Call(w.hwnd, uintptr(unsafe.Pointer(&ps)))
	w.mu.Lock()
	qr := w.qr
	w.mu.Unlock()
	if len(qr) == 0 {
		return
	}
	size := int(w.px(qrSize))
	module := size / len(qr)
	if module < 1 {
		module = 1
	}
	drawn := module * len(qr)
	left := (int(w.px(clientWidth)) - drawn) / 2
	top := int(w.px(qrTop)) + (size-drawn)/2
	white, _, _ := procGetStockObject.Call(whiteBrush)
	black, _, _ := procGetStockObject.Call(blackBrush)
	all := rect{int32(left), int32(top), int32(left + drawn), int32(top + drawn)}
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&all)), white)
	for y, row := range qr {
		for x, dark := range row {
			if !dark {
				continue
			}
			cell := rect{int32(left + x*module), int32(top + y*module), int32(left + (x+1)*module), int32(top + (y+1)*module)}
			procFillRect.Call(dc, uintptr(unsafe.Pointer(&cell)), black)
		}
	}
}

// post runs fn on the window's thread.
func (w *window) post(fn func()) {
	w.mu.Lock()
	w.queue = append(w.queue, fn)
	w.mu.Unlock()
	procPostMessage.Call(w.hwnd, wmApp, 0, 0)
}

func (w *window) runQueued() {
	w.mu.Lock()
	queue := w.queue
	w.queue = nil
	w.mu.Unlock()
	for _, fn := range queue {
		fn()
	}
}

// The view, called from the flow's goroutine.

func (w *window) addresses(choices []string, chosen string, remember bool) {
	w.post(func() {
		procSendMessage.Call(w.address, cbReset, 0, 0)
		for _, c := range choices {
			procSendMessage.Call(w.address, cbAdd, 0, uintptr(unsafe.Pointer(utf16(c))))
		}
		setText(w.address, chosen)
		check := uintptr(0)
		if remember {
			check = 1
		}
		procSendMessage.Call(w.remember, bmSetCheck, check, 0)
	})
}

func (w *window) code(pairing devices.Pairing, qr [][]bool) {
	w.post(func() {
		w.mu.Lock()
		w.qr = qr
		w.mu.Unlock()
		setText(w.link, pairing.URL)
		w.visible(w.link, pairing.URL != "")
		orType := ""
		if pairing.Code != "" {
			orType = labelOrType
			setText(w.show, labelNewCode)
		}
		setText(w.orType, orType)
		setText(w.codeText, pairing.Code)
		procInvalidateRect.Call(w.hwnd, 0, 1)
	})
}

func (w *window) say(text string) { w.post(func() { setText(w.status, text) }) }

func (w *window) asking(on bool) {
	w.post(func() {
		w.visible(w.allow, on)
		w.visible(w.deny, on)
	})
}

func (w *window) visible(h uintptr, on bool) {
	show := uintptr(swHide)
	if on {
		show = swShow
	}
	procShowWindow.Call(h, show)
}

func (w *window) busy(on bool) {
	w.post(func() {
		enable := uintptr(1)
		if on {
			enable = 0
		}
		procEnableWindow.Call(w.show, enable)
	})
}

func utf16(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		p, _ = windows.UTF16PtrFromString("")
	}
	return p
}

func setText(h uintptr, text string) {
	procSetWindowText.Call(h, uintptr(unsafe.Pointer(utf16(text))))
}

func textOf(h uintptr) string {
	n, _, _ := procGetWindowTextLen.Call(h)
	buf := make([]uint16, n+1)
	procGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return windows.UTF16ToString(buf)
}

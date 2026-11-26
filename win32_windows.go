package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	hidDLL   = syscall.NewLazyDLL("hid.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")

	pRegisterClassExW        = user32.NewProc("RegisterClassExW")
	pCreateWindowExW         = user32.NewProc("CreateWindowExW")
	pDefWindowProcW          = user32.NewProc("DefWindowProcW")
	pGetMessageW             = user32.NewProc("GetMessageW")
	pTranslateMessage        = user32.NewProc("TranslateMessage")
	pDispatchMessageW        = user32.NewProc("DispatchMessageW")
	pIsDialogMessageW        = user32.NewProc("IsDialogMessageW")
	pPostQuitMessage         = user32.NewProc("PostQuitMessage")
	pShowWindow              = user32.NewProc("ShowWindow")
	pUpdateWindow            = user32.NewProc("UpdateWindow")
	pSendMessageW            = user32.NewProc("SendMessageW")
	pPostMessageW            = user32.NewProc("PostMessageW")
	pSetWindowTextW          = user32.NewProc("SetWindowTextW")
	pGetWindowTextW          = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW    = user32.NewProc("GetWindowTextLengthW")
	pEnableWindow            = user32.NewProc("EnableWindow")
	pMessageBoxW             = user32.NewProc("MessageBoxW")
	pLoadImageW              = user32.NewProc("LoadImageW")
	pLoadCursorW             = user32.NewProc("LoadCursorW")
	pSetTimer                = user32.NewProc("SetTimer")
	pKillTimer               = user32.NewProc("KillTimer")
	pGetRawInputDeviceList   = user32.NewProc("GetRawInputDeviceList")
	pGetRawInputDeviceInfoW  = user32.NewProc("GetRawInputDeviceInfoW")
	pRegisterRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	pGetRawInputData         = user32.NewProc("GetRawInputData")
	pSendInput               = user32.NewProc("SendInput")
	pCreatePopupMenu         = user32.NewProc("CreatePopupMenu")
	pAppendMenuW             = user32.NewProc("AppendMenuW")
	pTrackPopupMenu          = user32.NewProc("TrackPopupMenu")
	pDestroyMenu             = user32.NewProc("DestroyMenu")
	pSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	pGetCursorPos            = user32.NewProc("GetCursorPos")
	pFindWindowW             = user32.NewProc("FindWindowW")
	pDestroyWindow           = user32.NewProc("DestroyWindow")
	pAdjustWindowRectEx      = user32.NewProc("AdjustWindowRectEx")
	pGetSystemMetrics        = user32.NewProc("GetSystemMetrics")
	pSetWindowPos            = user32.NewProc("SetWindowPos")
	pIsWindowVisible         = user32.NewProc("IsWindowVisible")
	pIsIconic                = user32.NewProc("IsIconic")
	pGetDC                   = user32.NewProc("GetDC")
	pReleaseDC               = user32.NewProc("ReleaseDC")
	pGetSysColor             = user32.NewProc("GetSysColor")
	pGetSysColorBrush        = user32.NewProc("GetSysColorBrush")
	pRegisterWindowMessageW  = user32.NewProc("RegisterWindowMessageW")
	pOpenClipboard           = user32.NewProc("OpenClipboard")
	pCloseClipboard          = user32.NewProc("CloseClipboard")
	pEmptyClipboard          = user32.NewProc("EmptyClipboard")
	pSetClipboardData        = user32.NewProc("SetClipboardData")

	pCreateFontW    = gdi32.NewProc("CreateFontW")
	pGetDeviceCaps  = gdi32.NewProc("GetDeviceCaps")
	pSetBkColor     = gdi32.NewProc("SetBkColor")
	pGetModuleHandW = kernel32.NewProc("GetModuleHandleW")
	pCreateMutexW   = kernel32.NewProc("CreateMutexW")
	pGlobalAlloc    = kernel32.NewProc("GlobalAlloc")
	pGlobalLock     = kernel32.NewProc("GlobalLock")
	pGlobalUnlock   = kernel32.NewProc("GlobalUnlock")

	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")
	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
	pInitCommonCtrlEx = comctl32.NewProc("InitCommonControlsEx")

	pHidD_GetProductString      = hidDLL.NewProc("HidD_GetProductString")
	pHidD_GetManufacturerString = hidDLL.NewProc("HidD_GetManufacturerString")

	pCoInitializeEx = ole32.NewProc("CoInitializeEx")
	pCoUninitialize = ole32.NewProc("CoUninitialize")

	pRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")

	pRtlGetVersion = ntdll.NewProc("RtlGetVersion")
)

const (
	WS_OVERLAPPED   = 0x00000000
	WS_CAPTION      = 0x00C00000
	WS_SYSMENU      = 0x00080000
	WS_MINIMIZEBOX  = 0x00020000
	WS_CHILD        = 0x40000000
	WS_VISIBLE      = 0x10000000
	WS_TABSTOP      = 0x00010000
	WS_GROUP        = 0x00020000
	WS_VSCROLL      = 0x00200000
	WS_HSCROLL      = 0x00100000
	WS_CLIPSIBLINGS = 0x04000000
	WS_CLIPCHILDREN = 0x02000000
	WS_BORDER       = 0x00800000

	WS_EX_CLIENTEDGE    = 0x00000200
	WS_EX_CONTROLPARENT = 0x00010000

	ES_MULTILINE   = 0x0004
	ES_AUTOVSCROLL = 0x0040
	ES_AUTOHSCROLL = 0x0080
	ES_READONLY    = 0x0800
	ES_NUMBER      = 0x2000

	BS_PUSHBUTTON   = 0x0000
	BS_AUTOCHECKBOX = 0x0003

	CBS_DROPDOWNLIST     = 0x0003
	LBS_NOTIFY           = 0x0001
	LBS_NOINTEGRALHEIGHT = 0x0100

	WM_CREATE              = 0x0001
	WM_DESTROY             = 0x0002
	WM_CLOSE               = 0x0010
	WM_SETFONT             = 0x0030
	WM_NOTIFY              = 0x004E
	WM_COMMAND             = 0x0111
	WM_SYSCOMMAND          = 0x0112
	WM_TIMER               = 0x0113
	WM_CTLCOLORSTATIC      = 0x0138
	WM_INPUT_DEVICE_CHANGE = 0x00FE
	WM_INPUT               = 0x00FF
	WM_LBUTTONDBLCLK       = 0x0203
	WM_RBUTTONUP           = 0x0205
	WM_LBUTTONUP           = 0x0202
	WM_APP                 = 0x8000

	SC_MINIMIZE = 0xF020

	EM_SETSEL       = 0x00B1
	EM_REPLACESEL   = 0x00C2
	EM_SETLIMITTEXT = 0x00C5
	EN_CHANGE       = 0x0300
	EN_KILLFOCUS    = 0x0200

	BM_GETCHECK = 0x00F0
	BM_SETCHECK = 0x00F1
	BN_CLICKED  = 0

	CB_ADDSTRING    = 0x0143
	CB_GETCURSEL    = 0x0147
	CB_RESETCONTENT = 0x014B
	CB_SETCURSEL    = 0x014E
	CBN_SELCHANGE   = 1

	LB_ADDSTRING    = 0x0180
	LB_RESETCONTENT = 0x0184
	LB_SETCURSEL    = 0x0186
	LB_GETCURSEL    = 0x0188
	LBN_SELCHANGE   = 1

	TCM_GETCURSEL   = 0x130B
	TCM_INSERTITEMW = 0x133E
	TCN_SELCHANGE   = ^uint32(550) // -551
	TCIF_TEXT       = 0x0001

	SW_HIDE       = 0
	SW_SHOWNORMAL = 1
	SW_SHOW       = 5
	SW_RESTORE    = 9

	MB_OK          = 0x00000000
	MB_YESNO       = 0x00000004
	MB_ICONERROR   = 0x00000010
	MB_ICONWARNING = 0x00000030
	MB_ICONINFO    = 0x00000040
	IDYES          = 6

	COLOR_WINDOW = 5

	RIDEV_INPUTSINK = 0x00000100
	RIDEV_DEVNOTIFY = 0x00002000
	RID_INPUT       = 0x10000003
	RIM_TYPEHID     = 2
	RIDI_DEVICENAME = 0x20000007
	RIDI_DEVICEINFO = 0x2000000b

	INPUT_KEYBOARD        = 1
	KEYEVENTF_EXTENDEDKEY = 0x0001
	KEYEVENTF_KEYUP       = 0x0002
	KEYEVENTF_UNICODE     = 0x0004

	NIM_ADD     = 0
	NIM_MODIFY  = 1
	NIM_DELETE  = 2
	NIF_MESSAGE = 0x01
	NIF_ICON    = 0x02
	NIF_TIP     = 0x04
	NIF_INFO    = 0x10

	MF_STRING       = 0x0000
	MF_SEPARATOR    = 0x0800
	TPM_RIGHTBUTTON = 0x0002
	TPM_RETURNCMD   = 0x0100

	IMAGE_ICON     = 1
	LR_DEFAULTSIZE = 0x0040
	LR_SHARED      = 0x8000
	SM_CXSMICON    = 49
	SM_CYSMICON    = 50
	SM_CXICON      = 11
	SM_CYICON      = 12
	SM_CXSCREEN    = 0
	SM_CYSCREEN    = 1
	LOGPIXELSY     = 90

	OFN_FILEMUSTEXIST = 0x00001000
	OFN_PATHMUSTEXIST = 0x00000800
	OFN_NOCHANGEDIR   = 0x00000008

	CF_UNICODETEXT = 13
	GMEM_MOVEABLE  = 0x0002

	SWP_NOZORDER = 0x0004
	SWP_NOMOVE   = 0x0002
)

type WNDCLASSEXW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type POINT struct{ X, Y int32 }

type MSG struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      POINT
	private uint32
}

type RECT struct{ Left, Top, Right, Bottom int32 }

type NMHDR struct {
	hwndFrom uintptr
	idFrom   uintptr
	code     uint32
}

type TCITEMW struct {
	mask        uint32
	dwState     uint32
	dwStateMask uint32
	pszText     *uint16
	cchTextMax  int32
	iImage      int32
	lParam      uintptr
}

type RAWINPUTDEVICELIST struct {
	hDevice uintptr
	dwType  uint32
}

type RID_DEVICE_INFO_HID struct {
	cbSize      uint32
	dwType      uint32
	dwVendorId  uint32
	dwProductId uint32
	dwVersion   uint32
	usUsagePage uint16
	usUsage     uint16
	_           [8]byte // 공용체 최대 크기(키보드 24바이트)까지 패딩 → 총 32
}

type RAWINPUTDEVICE struct {
	usUsagePage uint16
	usUsage     uint16
	dwFlags     uint32
	hwndTarget  uintptr
}

type KEYBDINPUT_INPUT struct {
	typ     uint32
	_       uint32
	wVk     uint16
	wScan   uint16
	dwFlags uint32
	time    uint32
	_       uint32
	extra   uintptr
	_       [8]byte // INPUT 공용체 크기(MOUSEINPUT 32바이트)에 맞춤 → 총 40
}

type NOTIFYICONDATAW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

type OPENFILENAMEW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	Flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	FlagsEx           uint32
}

type INITCOMMONCONTROLSEX struct {
	dwSize uint32
	dwICC  uint32
}

type OSVERSIONINFOW struct {
	size     uint32
	major    uint32
	minor    uint32
	build    uint32
	platform uint32
	csd      [128]uint16
}

// ---- 헬퍼 ----

func u16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("?")
	}
	return p
}

func ptr(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }

func sendMsg(h uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(msg), w, l)
	return r
}

func postMsg(h uintptr, msg uint32, w, l uintptr) {
	pPostMessageW.Call(h, uintptr(msg), w, l)
}

func setText(h uintptr, s string) { pSetWindowTextW.Call(h, ptr(u16(s))) }

func getText(h uintptr) string {
	n, _, _ := pGetWindowTextLengthW.Call(h)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func enable(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pEnableWindow.Call(h, v)
}

func show(h uintptr, on bool) {
	if on {
		pShowWindow.Call(h, SW_SHOW)
	} else {
		pShowWindow.Call(h, SW_HIDE)
	}
}

func isChecked(h uintptr) bool { return sendMsg(h, BM_GETCHECK, 0, 0) == 1 }

func setChecked(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	sendMsg(h, BM_SETCHECK, v, 0)
}

func msgBox(owner uintptr, text, title string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(owner, ptr(u16(text)), ptr(u16(title)), flags)
	return int(r)
}

func comboAdd(h uintptr, s string) { sendMsg(h, CB_ADDSTRING, 0, ptr(u16(s))) }
func comboSel(h uintptr) int       { return int(int32(sendMsg(h, CB_GETCURSEL, 0, 0))) }
func comboSetSel(h uintptr, i int) { sendMsg(h, CB_SETCURSEL, uintptr(i), 0) }

func listSel(h uintptr) int { return int(int32(sendMsg(h, LB_GETCURSEL, 0, 0))) }

func setClipboard(owner uintptr, s string) bool {
	r, _, _ := pOpenClipboard.Call(owner)
	if r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	u, _ := syscall.UTF16FromString(s)
	size := uintptr(len(u) * 2)
	hmem, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE, size)
	if hmem == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(hmem)
	if p == 0 {
		return false
	}
	dst := unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u))
	copy(dst, u)
	pGlobalUnlock.Call(hmem)
	pSetClipboardData.Call(CF_UNICODETEXT, hmem)
	return true
}

func osVersion() string {
	var v OSVERSIONINFOW
	v.size = uint32(unsafe.Sizeof(v))
	pRtlGetVersion.Call(uintptr(unsafe.Pointer(&v)))
	return "Windows " + itoa(int(v.major)) + "." + itoa(int(v.minor)) + " build " + itoa(int(v.build))
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

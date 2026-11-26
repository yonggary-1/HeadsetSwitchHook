package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// ---- 컨트롤 ID ----
const (
	idTab = 100 + iota
	idFilter
	idRefresh
	idHideRepeat
	idLog
	idClearLog
	idCopyLog
	idBugReport
	idBtnList
	idLearn
	idDelete
	idName
	idSave
)

const (
	idActType0   = 200 // +row
	idActEdit0   = 210
	idActBrowse0 = 220
	idActTest0   = 230
)

const (
	idLongMs = 300 + iota
	idDoubleMs
	idStartTray
	idCloseTray
	idAutostart
	idSaveSettings
	idOpenFolder
)

const (
	menuOpen = 1
	menuExit = 2
)

const (
	timerLearnCollect = 1
	timerLearnTimeout = 2
	timerDevRefresh   = 3
	timerGestureBase  = 10000
)

const (
	wmTray    = WM_APP + 1
	wmLogPump = WM_APP + 2
	wmShowMe  = WM_APP + 3
)

const windowClass = "HeadsetSwitchHookMainWindow"

var actTypeLabels = []string{"동작 없음", "프로그램 실행", "매크로"}
var actTypeValues = []string{ActNone, ActRun, ActMacro}

type Button struct {
	ID      int
	Cfg     *ButtonCfg
	pattern []byte
	mask    []byte
	pressed bool
	state   []byte
}

func (b *Button) hasAnyAction() bool {
	for _, a := range b.Cfg.Actions {
		if a.Type != ActNone && a.Type != "" {
			return true
		}
	}
	return false
}

func (b *Button) caps() ButtonCaps {
	dbl := b.Cfg.Actions[GDouble].Type
	return ButtonCaps{
		LongCapable: b.Cfg.Kind == KindMomentary,
		Immediate:   b.hasAnyAction() && (dbl == ActNone || dbl == ""),
	}
}

func (b *Button) matchesDevice(d *HidDevice) bool {
	c := b.Cfg
	return int(d.VID) == c.VID && int(d.PID) == c.PID && int(d.Page) == c.UsagePage && int(d.Usage) == c.Usage
}

type App struct {
	hwnd, hInst          uintptr
	dpi                  int
	font, monoFont, bold uintptr
	hIcon, hIconSm       uintptr
	taskbarMsg           uint32

	cfg      *Config
	cfgErr   error
	devices  map[uintptr]*HidDevice
	devList  []*HidDevice
	filter   string
	lastHex  map[string]string
	lastRep  map[string][]byte
	buttons  []*Button
	nextID   int
	engine   *Engine
	learner  Learner
	selBtn   int
	loading  bool
	quitting bool
	regCount int

	tabs   [3][]uintptr
	curTab int

	hTab, hFilter, hHideRep, hLog                  uintptr
	hList, hLearn, hDelete, hName, hInfo, hLearnSt uintptr
	hLastEvent, hHint, hToggleNote                 uintptr
	hActType, hActEdit, hActBrowse, hActTest       [3]uintptr
	hLongMs, hDoubleMs, hStartTray, hCloseTray     uintptr
	hAutostart, hAbout                             uintptr

	logShown []string
	history  []string
	mu       sync.Mutex
	pending  []string
}

var app *App

// ---- 스케줄러 (Win32 타이머) ----
type winSched struct{}

func gestureTimerID(id int, k TimerKind) uintptr { return uintptr(timerGestureBase + id*2 + int(k)) }

func (winSched) Start(id int, k TimerKind, ms int) {
	pSetTimer.Call(app.hwnd, gestureTimerID(id, k), uintptr(ms), 0)
}
func (winSched) Stop(id int, k TimerKind) { pKillTimer.Call(app.hwnd, gestureTimerID(id, k)) }

func S(v int) int { return v * app.dpi / 96 }

func main() {
	runtime.LockOSThread()
	defer func() {
		if r := recover(); r != nil {
			writeCrash(r)
		}
	}()

	startTray := false
	for _, a := range os.Args[1:] {
		if strings.EqualFold(a, "--tray") {
			startTray = true
		}
	}

	// 단일 실행
	_, _, err := pCreateMutexW.Call(0, 0, ptr(u16(`Local\HeadsetSwitchHook_SingleInstance`)))
	if err == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		if h, _, _ := pFindWindowW.Call(ptr(u16(windowClass)), 0); h != 0 {
			postMsg(h, wmShowMe, 0, 0)
		}
		return
	}

	app = &App{devices: map[uintptr]*HidDevice{}, lastHex: map[string]string{}, lastRep: map[string][]byte{}, selBtn: -1}
	app.cfg, app.cfgErr = loadConfig()
	app.engine = NewEngine(winSched{}, onGesture, app.cfg.Settings.LongMs, app.cfg.Settings.DoubleMs)
	for _, bc := range app.cfg.Buttons {
		app.addRuntimeButton(bc)
	}

	icc := INITCOMMONCONTROLSEX{dwSize: 8, dwICC: 0x00000008 | 0x00000004 | 0x00000040} // TAB | BAR | STANDARD
	pInitCommonCtrlEx.Call(uintptr(unsafe.Pointer(&icc)))

	app.hInst, _, _ = pGetModuleHandW.Call(0)
	hdc, _, _ := pGetDC.Call(0)
	dpi, _, _ := pGetDeviceCaps.Call(hdc, LOGPIXELSY)
	pReleaseDC.Call(0, hdc)
	app.dpi = int(dpi)
	if app.dpi < 96 {
		app.dpi = 96
	}

	cx, _, _ := pGetSystemMetrics.Call(SM_CXICON)
	cy, _, _ := pGetSystemMetrics.Call(SM_CYICON)
	app.hIcon, _, _ = pLoadImageW.Call(app.hInst, 1, IMAGE_ICON, cx, cy, 0)
	sx, _, _ := pGetSystemMetrics.Call(SM_CXSMICON)
	sy, _, _ := pGetSystemMetrics.Call(SM_CYSMICON)
	app.hIconSm, _, _ = pLoadImageW.Call(app.hInst, 1, IMAGE_ICON, sx, sy, 0)

	app.font = makeFont("Malgun Gothic", 9, 400)
	app.bold = makeFont("Malgun Gothic", 9, 700)
	app.monoFont = makeFont("Consolas", 9, 400)
	app.taskbarMsg = uint32(must(pRegisterWindowMessageW.Call(ptr(u16("TaskbarCreated")))))

	cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	wc := WNDCLASSEXW{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     app.hInst,
		hIcon:         app.hIcon,
		hIconSm:       app.hIconSm,
		hCursor:       cursor,
		hbrBackground: COLOR_WINDOW + 1,
		lpszClassName: u16(windowClass),
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uintptr(WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX | WS_CLIPCHILDREN)
	rc := RECT{0, 0, int32(S(880)), int32(S(640))}
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&rc)), style, 0, WS_EX_CONTROLPARENT)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	scrW, _, _ := pGetSystemMetrics.Call(SM_CXSCREEN)
	scrH, _, _ := pGetSystemMetrics.Call(SM_CYSCREEN)
	x, y := (int32(scrW)-w)/2, (int32(scrH)-h)/2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	title := fmt.Sprintf("%s v%s — 헤드셋/HID 버튼 재매핑", AppName, AppVersion)
	hwnd, _, _ := pCreateWindowExW.Call(WS_EX_CONTROLPARENT, ptr(u16(windowClass)), ptr(u16(title)), style,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, app.hInst, 0)
	if hwnd == 0 {
		msgBox(0, "메인 창을 만들 수 없습니다.", AppName, MB_ICONERROR)
		return
	}
	app.hwnd = hwnd
	app.createControls()
	app.addTrayIcon()
	app.refreshDevices(true)
	app.refreshButtonList(0)
	app.logf("%s v%s 시작 — %s", AppName, AppVersion, osVersion())
	if app.cfgErr != nil {
		app.logf("⚠ 설정 파일을 읽지 못해 기본값으로 시작합니다: %v", app.cfgErr)
	}
	app.logf("버튼을 누르면 아래에 HID 신호가 표시됩니다. 아무 신호도 안 나오면 그 버튼은 이 방식으로 읽을 수 없는 버튼입니다.")

	if startTray || app.cfg.Settings.StartToTray {
		pShowWindow.Call(hwnd, SW_HIDE)
	} else {
		pShowWindow.Call(hwnd, SW_SHOW)
		pUpdateWindow.Call(hwnd)
	}

	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func must(r, _ uintptr, _ error) uintptr { return r }

func makeFont(face string, pt, weight int) uintptr {
	hpx := -(pt*app.dpi + 36) / 72
	f, _, _ := pCreateFontW.Call(uintptr(int32(hpx)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE*/, 0, ptr(u16(face)))
	return f
}

func writeCrash(r interface{}) {
	p := filepath.Join(exeDir(), "headsetswitchhook_crash.log")
	s := fmt.Sprintf("[%s] %s v%s panic: %v\n%s\n", time.Now().Format("2006-01-02 15:04:05"), AppName, AppVersion, r, debug.Stack())
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString(s)
		f.Close()
	}
	msgBox(0, "예기치 않은 오류가 발생했습니다.\n"+p+" 에 내용을 기록했습니다.", AppName, MB_ICONERROR)
}

// ---- 컨트롤 생성 ----

// mk: tab = -1 이면 항상 표시
func (a *App) mk(tab int, exStyle uintptr, class, text string, style uintptr, x, y, w, h int, id int) uintptr {
	hw, _, _ := pCreateWindowExW.Call(exStyle, ptr(u16(class)), ptr(u16(text)), WS_CHILD|style,
		uintptr(S(x)), uintptr(S(y)), uintptr(S(w)), uintptr(S(h)), a.hwnd, uintptr(id), a.hInst, 0)
	sendMsg(hw, WM_SETFONT, a.font, 1)
	if tab >= 0 {
		a.tabs[tab] = append(a.tabs[tab], hw)
		if tab == 0 {
			show(hw, true)
		}
	} else {
		show(hw, true)
	}
	return hw
}

func (a *App) label(tab int, text string, x, y, w, h int) uintptr {
	return a.mk(tab, 0, "STATIC", text, 0, x, y, w, h, 0)
}

func (a *App) button(tab int, text string, x, y, w, h, id int) uintptr {
	return a.mk(tab, 0, "BUTTON", text, WS_TABSTOP|BS_PUSHBUTTON, x, y, w, h, id)
}

func (a *App) check(tab int, text string, x, y, w, h, id int) uintptr {
	return a.mk(tab, 0, "BUTTON", text, WS_TABSTOP|BS_AUTOCHECKBOX, x, y, w, h, id)
}

func (a *App) createControls() {
	a.hTab = a.mk(-1, 0, "SysTabControl32", "", WS_CLIPSIBLINGS|WS_TABSTOP, 8, 8, 864, 624, idTab)
	for i, t := range []string{"  신호 모니터  ", "  버튼 매핑  ", "  설정  "} {
		it := TCITEMW{mask: TCIF_TEXT, pszText: u16(t)}
		sendMsg(a.hTab, TCM_INSERTITEMW, uintptr(i), uintptr(unsafe.Pointer(&it)))
	}

	// ── 탭 0: 신호 모니터 ──
	a.label(0, "장치 필터:", 24, 52, 70, 20)
	a.hFilter = a.mk(0, 0, "COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|CBS_DROPDOWNLIST, 96, 48, 500, 320, idFilter)
	a.button(0, "장치 새로고침", 604, 47, 110, 26, idRefresh)
	a.hHideRep = a.check(0, "같은 값 반복 숨기기", 724, 50, 140, 22, idHideRepeat)
	setChecked(a.hHideRep, a.cfg.Settings.HideRepeats)
	a.label(0, "헤드셋 버튼을 눌러 보세요. 신호가 표시되면 재매핑할 수 있습니다. (아래 로그는 버그 리포트에도 들어갑니다)", 24, 80, 840, 20)
	a.hLog = a.mk(0, WS_EX_CLIENTEDGE, "EDIT", "", WS_TABSTOP|WS_VSCROLL|WS_HSCROLL|ES_MULTILINE|ES_READONLY|ES_AUTOVSCROLL|ES_AUTOHSCROLL, 24, 104, 832, 470, idLog)
	sendMsg(a.hLog, WM_SETFONT, a.monoFont, 1)
	sendMsg(a.hLog, EM_SETLIMITTEXT, 0, 0)
	a.button(0, "로그 지우기", 24, 586, 110, 28, idClearLog)
	a.button(0, "로그 복사", 142, 586, 110, 28, idCopyLog)
	a.button(0, "버그 리포트 저장", 260, 586, 140, 28, idBugReport)

	// ── 탭 1: 버튼 매핑 ──
	a.label(1, "등록된 버튼", 24, 50, 200, 20)
	a.hList = a.mk(1, WS_EX_CLIENTEDGE, "LISTBOX", "", WS_TABSTOP|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT, 24, 72, 230, 400, idBtnList)
	a.hLearn = a.button(1, "새 버튼 학습", 24, 480, 112, 30, idLearn)
	a.hDelete = a.button(1, "삭제", 142, 480, 112, 30, idDelete)
	a.hLearnSt = a.label(1, "", 24, 520, 230, 100)

	a.label(1, "이름", 272, 52, 40, 20)
	a.hName = a.mk(1, WS_EX_CLIENTEDGE, "EDIT", "", WS_TABSTOP|ES_AUTOHSCROLL, 316, 48, 300, 25, idName)
	a.hInfo = a.label(1, "", 272, 80, 584, 36)
	rowLabels := []string{"1회 누름", "2회 누름", "길게 누름"}
	for i := 0; i < 3; i++ {
		y := 124 + i*62
		lb := a.label(1, rowLabels[i], 272, y, 120, 20)
		sendMsg(lb, WM_SETFONT, a.bold, 1)
		a.hActType[i] = a.mk(1, 0, "COMBOBOX", "", WS_TABSTOP|CBS_DROPDOWNLIST, 272, y+22, 130, 200, idActType0+i)
		for _, l := range actTypeLabels {
			comboAdd(a.hActType[i], l)
		}
		a.hActEdit[i] = a.mk(1, WS_EX_CLIENTEDGE, "EDIT", "", WS_TABSTOP|ES_AUTOHSCROLL, 410, y+22, 300, 25, idActEdit0+i)
		a.hActBrowse[i] = a.button(1, "찾아보기", 716, y+21, 68, 27, idActBrowse0+i)
		a.hActTest[i] = a.button(1, "테스트", 790, y+21, 66, 27, idActTest0+i)
	}
	a.hToggleNote = a.label(1, "", 272, 310, 584, 20)
	a.hHint = a.label(1, strings.Join([]string{
		"■ 프로그램 실행: 실행 파일·문서·폴더·URL 경로. 인자가 있으면 경로를 따옴표로 감쌉니다.",
		"     예) \"C:\\Program Files\\App\\app.exe\" --옵션      https://github.com",
		"■ 매크로: 단계를 세미콜론(;)으로 구분합니다. (글자 속 ; 는 \\; 로 입력)",
		"     key ctrl+shift+m   키 조합      text 안녕하세요   글자 입력",
		"     wait 200   200ms 대기      run notepad.exe   프로그램 실행",
		"     예) key ctrl+c; wait 100; run notepad.exe; wait 800; key ctrl+v",
		"■ 키 이름: a~z 0~9 f1~f24 enter esc tab space backspace delete home end pgup pgdn",
		"     up down left right ctrl shift alt win volup voldown mute playpause next prev hangul",
		"■ 2회 누름 동작이 없으면 1회 누름이 지연 없이 바로 실행됩니다.",
	}, "\r\n"), 272, 336, 584, 190)
	a.hLastEvent = a.label(1, "마지막 감지: -", 272, 536, 584, 40)
	sendMsg(a.hLastEvent, WM_SETFONT, a.bold, 1)
	a.button(1, "저장", 776, 586, 80, 28, idSave)

	// ── 탭 2: 설정 ──
	a.label(2, "길게 누름 판정 시간 (ms)", 32, 60, 220, 20)
	a.hLongMs = a.mk(2, WS_EX_CLIENTEDGE, "EDIT", itoa(a.cfg.Settings.LongMs), WS_TABSTOP|ES_NUMBER, 260, 56, 80, 25, idLongMs)
	a.label(2, "(100~5000, 기본 600)", 350, 60, 200, 20)
	a.label(2, "2회 누름 인식 간격 (ms)", 32, 96, 220, 20)
	a.hDoubleMs = a.mk(2, WS_EX_CLIENTEDGE, "EDIT", itoa(a.cfg.Settings.DoubleMs), WS_TABSTOP|ES_NUMBER, 260, 92, 80, 25, idDoubleMs)
	a.label(2, "(100~5000, 기본 350)", 350, 96, 200, 20)
	a.hStartTray = a.check(2, "프로그램 시작 시 트레이로 숨기기", 32, 136, 400, 22, idStartTray)
	a.hCloseTray = a.check(2, "창 닫기(X) 누르면 종료하지 않고 트레이로 숨기기", 32, 164, 400, 22, idCloseTray)
	a.hAutostart = a.check(2, "Windows 로그인 시 자동 실행 (트레이로 시작)", 32, 192, 400, 22, idAutostart)
	setChecked(a.hStartTray, a.cfg.Settings.StartToTray)
	setChecked(a.hCloseTray, a.cfg.Settings.CloseToTray)
	setChecked(a.hAutostart, autostartEnabled())
	a.button(2, "설정 저장", 32, 232, 120, 30, idSaveSettings)
	a.button(2, "프로그램 폴더 열기", 160, 232, 150, 30, idOpenFolder)
	a.hAbout = a.label(2, strings.Join([]string{
		fmt.Sprintf("%s v%s", AppName, AppVersion),
		AppRepo,
		"",
		"설정 파일: " + configPath(),
		"",
		"동작 방식: Windows Raw Input으로 HID 장치의 신호를 백그라운드에서 받아,",
		"학습해 둔 버튼 신호와 비교한 뒤 1회/2회/길게 누름을 판정해 동작을 실행합니다.",
		"원래 버튼 기능(예: 볼륨 조절)은 막지 않고 그대로 동작합니다.",
		"관리자 권한으로 실행된 창에는 매크로 키 입력이 전달되지 않습니다.",
	}, "\r\n"), 32, 290, 820, 200)

	// 탭 컨트롤을 Z순서 맨 아래로 (다른 컨트롤의 클릭을 가로채지 않게)
	pSetWindowPos.Call(a.hTab, 1 /*HWND_BOTTOM*/, 0, 0, 0, 0, SWP_NOMOVE|0x0001 /*NOSIZE*/ |0x0010 /*NOACTIVATE*/)

	a.loadButtonEditor()
}

func (a *App) switchTab(i int) {
	a.curTab = i
	for t := 0; t < 3; t++ {
		for _, h := range a.tabs[t] {
			show(h, t == i)
		}
	}
}

// ---- 로그 ----

func (a *App) logf(format string, args ...interface{}) {
	line := time.Now().Format("15:04:05.000") + "  " + fmt.Sprintf(format, args...)
	a.history = append(a.history, line)
	if len(a.history) > 3000 {
		a.history = a.history[len(a.history)-2000:]
	}
	if a.hLog == 0 {
		return
	}
	a.logShown = append(a.logShown, line)
	if len(a.logShown) > 1500 {
		a.logShown = a.logShown[len(a.logShown)-1000:]
		setText(a.hLog, strings.Join(a.logShown, "\r\n")+"\r\n")
		sendMsg(a.hLog, EM_SETSEL, 0x7FFFFFFF, 0x7FFFFFFF)
		sendMsg(a.hLog, EM_REPLACESEL, 0, ptr(u16("")))
		return
	}
	sendMsg(a.hLog, EM_SETSEL, 0x7FFFFFFF, 0x7FFFFFFF)
	sendMsg(a.hLog, EM_REPLACESEL, 0, ptr(u16(line+"\r\n")))
}

// logAsync: 다른 고루틴에서 호출 가능
func logAsync(s string) {
	app.mu.Lock()
	app.pending = append(app.pending, s)
	app.mu.Unlock()
	postMsg(app.hwnd, wmLogPump, 0, 0)
}

func (a *App) drainLog() {
	a.mu.Lock()
	p := a.pending
	a.pending = nil
	a.mu.Unlock()
	for _, s := range p {
		a.logf("%s", s)
	}
}

// ---- 장치 ----

func (a *App) refreshDevices(logIt bool) {
	list := enumHidDevices()
	a.devices = map[uintptr]*HidDevice{}
	for _, d := range list {
		a.devices[d.Handle] = d
	}
	a.devList = list
	n, err := registerRawInput(a.hwnd, list)
	a.regCount = n
	if logIt {
		a.logf("HID 장치 %d개 발견, 신호 종류 %d개 수신 등록", len(list), n)
	}
	if err != nil {
		a.logf("⚠ %v", err)
	}
	sendMsg(a.hFilter, CB_RESETCONTENT, 0, 0)
	comboAdd(a.hFilter, "전체 장치")
	sel := 0
	for i, d := range list {
		comboAdd(a.hFilter, d.Label())
		if d.Key() == a.filter {
			sel = i + 1
		}
	}
	if sel == 0 {
		a.filter = ""
	}
	comboSetSel(a.hFilter, sel)
}

func (a *App) deviceFor(h uintptr) *HidDevice {
	if d, ok := a.devices[h]; ok {
		return d
	}
	d := queryDevice(h)
	if d != nil {
		a.devices[h] = d
	}
	return d
}

// ---- 입력 처리 ----

func (a *App) onRawInput(lparam uintptr) {
	h, reps := readRawHID(lparam)
	if len(reps) == 0 {
		return
	}
	d := a.deviceFor(h)
	if d == nil {
		return
	}
	key := d.Key()
	for _, r := range reps {
		stream := key + "|" + itoa(int(r[0])) + "|" + itoa(len(r))
		hx := hexSpaced(r)
		repeat := a.lastHex[stream] == hx
		a.lastHex[stream] = hx

		// 학습
		if a.learner.Phase != LIdle {
			a.feedLearner(d, r)
		}

		// 모니터 로그
		if (a.filter == "" || a.filter == key) && !(repeat && isChecked(a.hHideRep)) {
			a.logf("[%s]  len=%d  %s", d.Short(), len(r), hx)
		}

		// 버튼 판정
		if a.learner.Phase == LIdle {
			for _, b := range a.buttons {
				if b.matchesDevice(d) {
					a.processButton(b, r)
				}
			}
		}
		a.lastRep[stream] = r
	}
}

func (a *App) processButton(b *Button, r []byte) {
	if !sameLayout(r, b.pattern) {
		return
	}
	if b.Cfg.Kind == KindToggle {
		cur := andBytes(r, b.mask)
		if b.state == nil {
			b.state = cur
			return
		}
		if !bytes.Equal(cur, b.state) {
			b.state = cur
			a.logf("  ● '%s' 신호 변화(토글)", b.Cfg.Name)
			a.engine.Click(b.ID, b.caps())
		}
		return
	}
	p := maskedEqual(r, b.pattern, b.mask)
	if p && !b.pressed {
		b.pressed = true
		a.logf("  ● '%s' 눌림", b.Cfg.Name)
		a.engine.Down(b.ID, b.caps())
	} else if !p && b.pressed {
		b.pressed = false
		a.logf("  ○ '%s' 뗌", b.Cfg.Name)
		a.engine.Up(b.ID, b.caps())
	}
}

func onGesture(id int, g Gesture) {
	a := app
	var b *Button
	for _, x := range a.buttons {
		if x.ID == id {
			b = x
		}
	}
	if b == nil {
		return
	}
	act := b.Cfg.Actions[g]
	desc := "동작 없음"
	switch act.Type {
	case ActRun:
		desc = "프로그램 실행: " + act.Target
	case ActMacro:
		desc = "매크로: " + act.Target
	}
	a.logf("▶ '%s' %s → %s", b.Cfg.Name, g.Label(), desc)
	setText(a.hLastEvent, fmt.Sprintf("마지막 감지: '%s' %s  (%s)", b.Cfg.Name, g.Label(), time.Now().Format("15:04:05")))
	if act.Type == ActRun || act.Type == ActMacro {
		runAction(act, fmt.Sprintf("'%s' %s", b.Cfg.Name, g.Label()), 0, logAsync)
	}
}

// ---- 버튼 목록/런타임 ----

func (a *App) addRuntimeButton(bc *ButtonCfg) *Button {
	a.nextID++
	b := &Button{ID: a.nextID, Cfg: bc, pattern: parseHex(bc.Pattern), mask: parseHex(bc.Mask)}
	if bc.Kind == KindToggle {
		b.state = parseHex(bc.State)
	}
	a.buttons = append(a.buttons, b)
	return b
}

func kindLabel(k string) string {
	if k == KindToggle {
		return "토글형"
	}
	return "순간형"
}

func (a *App) refreshButtonList(sel int) {
	sendMsg(a.hList, LB_RESETCONTENT, 0, 0)
	for _, b := range a.buttons {
		sendMsg(a.hList, LB_ADDSTRING, 0, ptr(u16(fmt.Sprintf("%s  [%s]", b.Cfg.Name, kindLabel(b.Cfg.Kind)))))
	}
	if sel >= len(a.buttons) {
		sel = len(a.buttons) - 1
	}
	a.selBtn = sel
	if sel >= 0 {
		sendMsg(a.hList, LB_SETCURSEL, uintptr(sel), 0)
	}
	a.loadButtonEditor()
}

func (a *App) current() *Button {
	if a.selBtn < 0 || a.selBtn >= len(a.buttons) {
		return nil
	}
	return a.buttons[a.selBtn]
}

func (a *App) loadButtonEditor() {
	if a.hName == 0 {
		return
	}
	a.loading = true
	defer func() { a.loading = false }()
	b := a.current()
	has := b != nil
	enable(a.hName, has)
	enable(a.hDelete, has && a.learner.Phase == LIdle)
	if !has {
		setText(a.hName, "")
		setText(a.hInfo, "등록된 버튼이 없습니다. 왼쪽 아래 [새 버튼 학습]을 눌러 시작하세요.")
		setText(a.hToggleNote, "")
		for i := 0; i < 3; i++ {
			comboSetSel(a.hActType[i], 0)
			setText(a.hActEdit[i], "")
			enable(a.hActType[i], false)
			enable(a.hActEdit[i], false)
			enable(a.hActBrowse[i], false)
			enable(a.hActTest[i], false)
		}
		return
	}
	c := b.Cfg
	setText(a.hName, c.Name)
	setText(a.hInfo, fmt.Sprintf("장치: %04X:%04X %s 0x%04X/0x%04X  %s\r\n형식: %s   신호: %s   마스크: %s",
		c.VID, c.PID, pageName(uint16(c.UsagePage)), c.UsagePage, c.Usage, c.Product, kindLabel(c.Kind), c.Pattern, c.Mask))
	if c.Kind == KindToggle {
		setText(a.hToggleNote, "※ 토글형 버튼(누를 때마다 신호가 한 번만 옴)이라 '길게 누름'은 감지할 수 없습니다.")
	} else {
		setText(a.hToggleNote, "")
	}
	for i := 0; i < 3; i++ {
		act := c.Actions[i]
		idx := 0
		for j, v := range actTypeValues {
			if v == act.Type {
				idx = j
			}
		}
		rowOK := !(i == int(GLong) && c.Kind == KindToggle)
		comboSetSel(a.hActType[i], idx)
		setText(a.hActEdit[i], act.Target)
		enable(a.hActType[i], rowOK)
		enable(a.hActEdit[i], rowOK && idx != 0)
		enable(a.hActBrowse[i], rowOK && idx == 1)
		enable(a.hActTest[i], rowOK && idx != 0)
	}
}

// readEditor: 화면 값을 현재 버튼 설정에 반영
func (a *App) readEditor() {
	b := a.current()
	if b == nil || a.loading {
		return
	}
	if n := strings.TrimSpace(getText(a.hName)); n != "" {
		b.Cfg.Name = n
	}
	for i := 0; i < 3; i++ {
		idx := comboSel(a.hActType[i])
		if idx < 0 {
			idx = 0
		}
		b.Cfg.Actions[i] = Action{Type: actTypeValues[idx], Target: strings.TrimSpace(getText(a.hActEdit[i]))}
	}
}

func (a *App) save() {
	a.readEditor()
	a.cfg.Buttons = nil
	for _, b := range a.buttons {
		a.cfg.Buttons = append(a.cfg.Buttons, b.Cfg)
	}
	if err := saveConfig(a.cfg); err != nil {
		a.logf("⚠ 설정 저장 실패: %v", err)
		msgBox(a.hwnd, "설정 저장 실패:\n"+err.Error(), AppName, MB_ICONERROR)
	}
}

func (a *App) validateActions(b *Button) string {
	var probs []string
	for i, act := range b.Cfg.Actions {
		if act.Type == ActNone {
			continue
		}
		if act.Target == "" {
			probs = append(probs, fmt.Sprintf("%s: 내용이 비어 있습니다", Gesture(i).Label()))
			continue
		}
		if act.Type == ActMacro {
			if _, err := ParseMacro(act.Target); err != nil {
				probs = append(probs, fmt.Sprintf("%s 매크로: %v", Gesture(i).Label(), err))
			}
		}
	}
	return strings.Join(probs, "\r\n")
}

// ---- 학습 ----

func (a *App) startLearning() {
	a.learner.Start(a.filter)
	setText(a.hLearn, "학습 취소")
	enable(a.hDelete, false)
	msg := "헤드셋 버튼을 한 번 짧게 눌렀다 떼세요.\r\n(15초 안에)"
	if a.filter != "" {
		msg += "\r\n※ 모니터 탭의 장치 필터가 적용 중입니다."
	}
	setText(a.hLearnSt, msg)
	a.logf("── 버튼 학습 시작: 버튼을 한 번 짧게 눌렀다 떼세요 ──")
	pSetTimer.Call(a.hwnd, timerLearnTimeout, 15000, 0)
}

func (a *App) stopLearning(status string) {
	a.learner.Cancel()
	pKillTimer.Call(a.hwnd, timerLearnCollect)
	pKillTimer.Call(a.hwnd, timerLearnTimeout)
	setText(a.hLearn, "새 버튼 학습")
	setText(a.hLearnSt, status)
	enable(a.hDelete, a.current() != nil)
}

func (a *App) feedLearner(d *HidDevice, r []byte) {
	switch a.learner.Feed(d.Key(), r) {
	case EvBeginCollect:
		setText(a.hLearnSt, "신호 감지: "+d.Short()+"\r\n분석 중...")
		pKillTimer.Call(a.hwnd, timerLearnTimeout)
		pSetTimer.Call(a.hwnd, timerLearnCollect, 1500, 0)
	case EvDone:
		a.finishLearning(d)
	}
}

func (a *App) onLearnCollectDone() {
	pKillTimer.Call(a.hwnd, timerLearnCollect)
	switch a.learner.CollectDone() {
	case EvDone:
		a.finishLearning(a.deviceByKey(a.learner.Dev))
	case EvNeedSecond:
		setText(a.hLearnSt, "신호가 한 번만 왔습니다(토글형일 수 있음).\r\n같은 버튼을 한 번 더 눌러 주세요. (10초 안에)")
		a.logf("   신호가 1개뿐 → 토글형 확인을 위해 한 번 더 눌러 주세요")
		pSetTimer.Call(a.hwnd, timerLearnTimeout, 10000, 0)
	}
}

func (a *App) deviceByKey(k string) *HidDevice {
	for _, d := range a.devices {
		if d.Key() == k {
			return d
		}
	}
	return nil
}

func (a *App) finishLearning(d *HidDevice) {
	res := a.learner.Result
	pKillTimer.Call(a.hwnd, timerLearnTimeout)
	pKillTimer.Call(a.hwnd, timerLearnCollect)
	if res == nil || d == nil {
		a.stopLearning("학습 실패: 장치 정보를 찾지 못했습니다.")
		return
	}
	// 중복 검사
	for i, b := range a.buttons {
		if b.matchesDevice(d) && bytes.Equal(b.mask, res.Mask) && b.pattern != nil && sameLayout(b.pattern, res.Pattern) {
			a.stopLearning(fmt.Sprintf("이미 등록된 버튼('%s')과 같은 신호입니다.", b.Cfg.Name))
			a.refreshButtonList(i)
			return
		}
	}
	bc := &ButtonCfg{
		Name:       fmt.Sprintf("버튼 %d", len(a.buttons)+1),
		VID:        int(d.VID),
		PID:        int(d.PID),
		UsagePage:  int(d.Page),
		Usage:      int(d.Usage),
		Product:    d.Product,
		DevicePath: d.Path,
		Kind:       res.Kind,
		Pattern:    hexSpaced(res.Pattern),
		Mask:       hexSpaced(res.Mask),
	}
	if res.Kind == KindToggle {
		bc.State = hexSpaced(res.State)
	}
	for i := range bc.Actions {
		bc.Actions[i].Type = ActNone
	}
	b := a.addRuntimeButton(bc)
	a.logf("── 학습 완료: '%s' %s, 신호 %s, 마스크 %s ──", bc.Name, kindLabel(bc.Kind), bc.Pattern, bc.Mask)
	note := "학습 완료! (" + kindLabel(bc.Kind) + ")\r\n오른쪽에서 이름과 동작을 정한 뒤 [저장]을 누르세요."
	if bc.Kind == KindToggle {
		note += "\r\n토글형은 길게 누름을 감지할 수 없습니다."
	}
	a.stopLearning(note)
	a.refreshButtonList(len(a.buttons) - 1)
	_ = b
	a.save()
}

// ---- 기타 동작 ----

func (a *App) browse(row int) {
	buf := make([]uint16, 1024)
	filter := u16("프로그램 (*.exe;*.bat;*.cmd;*.lnk)\x00*.exe;*.bat;*.cmd;*.lnk\x00모든 파일 (*.*)\x00*.*\x00\x00")
	ofn := OPENFILENAMEW{
		hwndOwner:   a.hwnd,
		lpstrFilter: filter,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16("실행할 프로그램 선택"),
		Flags:       OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_NOCHANGEDIR,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	if r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn))); r != 0 {
		p := syscall.UTF16ToString(buf)
		setText(a.hActEdit[row], `"`+p+`"`)
		a.readEditor()
	}
}

func (a *App) testAction(row int) {
	a.readEditor()
	b := a.current()
	if b == nil {
		return
	}
	act := b.Cfg.Actions[row]
	if act.Type == ActMacro {
		if _, err := ParseMacro(act.Target); err != nil {
			msgBox(a.hwnd, "매크로 오류:\n"+err.Error(), AppName, MB_ICONWARNING)
			return
		}
		a.logf("테스트: '%s' %s 매크로를 3초 후 실행합니다 (그동안 입력받을 창을 클릭하세요)", b.Cfg.Name, Gesture(row).Label())
		runAction(act, "테스트 "+Gesture(row).Label(), 3*time.Second, logAsync)
		return
	}
	a.logf("테스트: '%s' %s 실행", b.Cfg.Name, Gesture(row).Label())
	runAction(act, "테스트 "+Gesture(row).Label(), 0, logAsync)
}

func (a *App) deleteButton() {
	b := a.current()
	if b == nil {
		return
	}
	if msgBox(a.hwnd, fmt.Sprintf("'%s' 버튼을 삭제할까요?", b.Cfg.Name), AppName, MB_YESNO|MB_ICONWARNING) != IDYES {
		return
	}
	a.engine.Reset(b.ID)
	i := a.selBtn
	a.buttons = append(a.buttons[:i], a.buttons[i+1:]...)
	a.selBtn = -1
	a.save()
	if i > 0 {
		i--
	}
	if len(a.buttons) == 0 {
		i = -1
	}
	a.refreshButtonList(i)
}

func (a *App) saveSettings() {
	lm := clampMs(atoiSafe(getText(a.hLongMs)), -1)
	dm := clampMs(atoiSafe(getText(a.hDoubleMs)), -1)
	if lm < 0 || dm < 0 {
		msgBox(a.hwnd, "시간 값은 100~5000 사이로 입력하세요.", AppName, MB_ICONWARNING)
		return
	}
	s := &a.cfg.Settings
	s.LongMs, s.DoubleMs = lm, dm
	s.StartToTray = isChecked(a.hStartTray)
	s.CloseToTray = isChecked(a.hCloseTray)
	a.engine.LongMs, a.engine.DoubleMs = lm, dm
	if err := setAutostart(isChecked(a.hAutostart)); err != nil {
		a.logf("⚠ 자동 실행 설정 실패: %v", err)
	}
	setChecked(a.hAutostart, autostartEnabled())
	a.save()
	a.logf("설정 저장: 길게 %dms, 2회 간격 %dms, 시작 시 트레이 %v, 닫기→트레이 %v, 자동 실행 %v",
		lm, dm, s.StartToTray, s.CloseToTray, autostartEnabled())
	msgBox(a.hwnd, "설정을 저장했습니다.", AppName, MB_ICONINFO)
}

func atoiSafe(s string) int {
	n := 0
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 6 {
		return -1
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return -1
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (a *App) writeBugReport() {
	a.readEditor()
	ver := strings.ReplaceAll(AppVersion, ".", "")
	name := fmt.Sprintf("%s_%s_bug_report_%s.txt", strings.ToLower(AppName), ver, time.Now().Format("20060102150405"))
	p := filepath.Join(exeDir(), name)
	var sb strings.Builder
	w := func(f string, args ...interface{}) { sb.WriteString(fmt.Sprintf(f, args...) + "\r\n") }
	w("%s v%s 버그 리포트", AppName, AppVersion)
	w("작성 시각: %s", time.Now().Format("2006-01-02 15:04:05"))
	w("OS: %s / DPI %d", osVersion(), a.dpi)
	exe, _ := os.Executable()
	w("실행 파일: %s", exe)
	w("설정 파일: %s", configPath())
	w("Raw Input 등록 수: %d", a.regCount)
	w("")
	w("[설정]")
	st := a.cfg.Settings
	w("길게 %dms / 2회 간격 %dms / 시작 시 트레이 %v / 닫기→트레이 %v / 자동 실행 %v / 반복 숨기기 %v",
		st.LongMs, st.DoubleMs, st.StartToTray, st.CloseToTray, autostartEnabled(), isChecked(a.hHideRep))
	w("")
	w("[HID 장치 %d개]", len(a.devList))
	for _, d := range a.devList {
		w("%s  | 제조사: %s", d.Label(), d.Manufacturer)
		w("    %s", d.Path)
	}
	w("")
	w("[등록된 버튼 %d개]", len(a.buttons))
	for _, b := range a.buttons {
		c := b.Cfg
		w("'%s' %04X:%04X 0x%04X/0x%04X %s 신호[%s] 마스크[%s] 상태[%s]", c.Name, c.VID, c.PID, c.UsagePage, c.Usage, kindLabel(c.Kind), c.Pattern, c.Mask, c.State)
		for i, act := range c.Actions {
			w("    %s: %s %s", Gesture(i).Label(), act.Type, act.Target)
		}
	}
	w("")
	w("[최근 로그 %d줄]", len(a.history))
	for _, l := range a.history {
		w("%s", l)
	}
	if err := os.WriteFile(p, []byte("\xEF\xBB\xBF"+sb.String()), 0o644); err != nil {
		msgBox(a.hwnd, "버그 리포트 저장 실패:\n"+err.Error(), AppName, MB_ICONERROR)
		return
	}
	a.logf("버그 리포트 저장: %s", p)
	msgBox(a.hwnd, "버그 리포트를 저장했습니다.\n"+p, AppName, MB_ICONINFO)
}

// ---- 트레이 ----

func (a *App) trayData() *NOTIFYICONDATAW {
	nid := &NOTIFYICONDATAW{hWnd: a.hwnd, uID: 1, uFlags: NIF_MESSAGE | NIF_ICON | NIF_TIP, uCallbackMessage: wmTray, hIcon: a.hIconSm}
	nid.cbSize = uint32(unsafe.Sizeof(*nid))
	tip, _ := syscall.UTF16FromString(fmt.Sprintf("%s v%s", AppName, AppVersion))
	copy(nid.szTip[:len(nid.szTip)-1], tip)
	return nid
}

func (a *App) addTrayIcon() {
	pShellNotifyIconW.Call(NIM_ADD, uintptr(unsafe.Pointer(a.trayData())))
}

func (a *App) removeTrayIcon() {
	pShellNotifyIconW.Call(NIM_DELETE, uintptr(unsafe.Pointer(a.trayData())))
}

func (a *App) showMain() {
	pShowWindow.Call(a.hwnd, SW_SHOW)
	if r, _, _ := pIsIconic.Call(a.hwnd); r != 0 {
		pShowWindow.Call(a.hwnd, SW_RESTORE)
	}
	pSetForegroundWindow.Call(a.hwnd)
}

func (a *App) trayMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	pAppendMenuW.Call(m, MF_STRING, menuOpen, ptr(u16("열기")))
	pAppendMenuW.Call(m, MF_SEPARATOR, 0, 0)
	pAppendMenuW.Call(m, MF_STRING, menuExit, ptr(u16("종료")))
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(m, TPM_RIGHTBUTTON|TPM_RETURNCMD, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pDestroyMenu.Call(m)
	switch cmd {
	case menuOpen:
		a.showMain()
	case menuExit:
		a.quit()
	}
}

func (a *App) quit() {
	a.quitting = true
	a.save()
	pDestroyWindow.Call(a.hwnd)
}

// ---- 창 프로시저 ----

func wndProc(hwnd uintptr, msg uint32, wparam, lparam uintptr) (ret uintptr) {
	defer func() {
		if r := recover(); r != nil {
			writeCrash(r)
			ret = 0
		}
	}()
	a := app
	if a == nil || a.hwnd == 0 {
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
		return r
	}
	switch msg {
	case WM_INPUT:
		a.onRawInput(lparam)
		r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
		return r
	case WM_INPUT_DEVICE_CHANGE:
		pSetTimer.Call(hwnd, timerDevRefresh, 800, 0)
		return 0
	case WM_TIMER:
		id := int(wparam)
		switch {
		case id >= timerGestureBase:
			pKillTimer.Call(hwnd, wparam)
			n := id - timerGestureBase
			a.engine.OnTimer(n/2, TimerKind(n%2))
		case id == timerLearnCollect:
			a.onLearnCollectDone()
		case id == timerLearnTimeout:
			a.logf("── 학습 시간 초과: 신호가 들어오지 않았습니다 ──")
			a.stopLearning("시간 초과: 신호가 없었습니다.\r\n모니터 탭에서 버튼 신호가 보이는지 먼저 확인하세요.")
		case id == timerDevRefresh:
			pKillTimer.Call(hwnd, wparam)
			a.refreshDevices(false)
			a.logf("장치 변경 감지 → 목록 갱신 (HID %d개)", len(a.devList))
		}
		return 0
	case WM_NOTIFY:
		h := (*NMHDR)(unsafe.Pointer(lparam))
		if h.idFrom == idTab && h.code == TCN_SELCHANGE {
			a.readEditor()
			a.switchTab(int(sendMsg(a.hTab, TCM_GETCURSEL, 0, 0)))
		}
		return 0
	case WM_CTLCOLORSTATIC:
		pSetBkColor.Call(wparam, must(pGetSysColor.Call(COLOR_WINDOW)))
		br, _, _ := pGetSysColorBrush.Call(COLOR_WINDOW)
		return br
	case WM_COMMAND:
		a.onCommand(int(wparam&0xFFFF), int((wparam>>16)&0xFFFF))
		return 0
	case wmTray:
		switch uint32(lparam & 0xFFFF) {
		case WM_LBUTTONDBLCLK, WM_LBUTTONUP:
			a.showMain()
		case WM_RBUTTONUP:
			a.trayMenu()
		}
		return 0
	case wmLogPump:
		a.drainLog()
		return 0
	case wmShowMe:
		a.showMain()
		return 0
	case WM_CLOSE:
		a.readEditor()
		if a.cfg.Settings.CloseToTray && !a.quitting {
			a.save()
			pShowWindow.Call(hwnd, SW_HIDE)
			return 0
		}
		a.quit()
		return 0
	case WM_DESTROY:
		a.removeTrayIcon()
		pPostQuitMessage.Call(0)
		return 0
	}
	if msg == a.taskbarMsg && msg != 0 {
		a.addTrayIcon()
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wparam, lparam)
	return r
}

func (a *App) onCommand(id, code int) {
	switch {
	case id == idFilter && code == CBN_SELCHANGE:
		i := comboSel(a.hFilter)
		if i <= 0 || i-1 >= len(a.devList) {
			a.filter = ""
		} else {
			a.filter = a.devList[i-1].Key()
			a.logf("필터: %s", a.devList[i-1].Label())
		}
	case id == idRefresh:
		a.refreshDevices(true)
	case id == idHideRepeat && code == BN_CLICKED:
		a.cfg.Settings.HideRepeats = isChecked(a.hHideRep)
		a.save()
	case id == idClearLog:
		a.logShown = nil
		setText(a.hLog, "")
	case id == idCopyLog:
		if setClipboard(a.hwnd, strings.Join(a.logShown, "\r\n")) {
			a.logf("로그를 클립보드에 복사했습니다")
		}
	case id == idBugReport:
		a.writeBugReport()
	case id == idBtnList && code == LBN_SELCHANGE:
		a.readEditor()
		a.selBtn = listSel(a.hList)
		a.loadButtonEditor()
	case id == idLearn:
		if a.learner.Phase != LIdle {
			a.logf("── 학습 취소 ──")
			a.stopLearning("학습을 취소했습니다.")
		} else {
			a.readEditor()
			a.startLearning()
		}
	case id == idDelete:
		a.deleteButton()
	case id == idName && code == EN_KILLFOCUS:
		a.readEditor()
		a.refreshListLabelsKeepSel()
	case id == idSave:
		a.readEditor()
		if b := a.current(); b != nil {
			if p := a.validateActions(b); p != "" {
				msgBox(a.hwnd, "저장은 했지만 확인이 필요한 항목이 있습니다:\r\n\r\n"+p, AppName, MB_ICONWARNING)
			}
		}
		a.save()
		a.refreshListLabelsKeepSel()
		a.logf("버튼 설정 저장")
	case id >= idActEdit0 && id < idActEdit0+3 && code == EN_KILLFOCUS:
		a.readEditor()
	case id >= idActType0 && id < idActType0+3 && code == CBN_SELCHANGE:
		a.readEditor()
		a.loadButtonEditor()
	case id >= idActBrowse0 && id < idActBrowse0+3:
		a.browse(id - idActBrowse0)
	case id >= idActTest0 && id < idActTest0+3:
		a.testAction(id - idActTest0)
	case id == idSaveSettings:
		a.saveSettings()
	case id == idOpenFolder:
		shellRun(`"` + exeDir() + `"`)
	}
}

func (a *App) refreshListLabelsKeepSel() {
	sel := a.selBtn
	a.refreshButtonList(sel)
}

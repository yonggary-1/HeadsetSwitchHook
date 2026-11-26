package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

func keyInput(vk uint16, ext, up bool) KEYBDINPUT_INPUT {
	var f uint32
	if ext {
		f |= KEYEVENTF_EXTENDEDKEY
	}
	if up {
		f |= KEYEVENTF_KEYUP
	}
	return KEYBDINPUT_INPUT{typ: INPUT_KEYBOARD, wVk: vk, dwFlags: f}
}

func sendInputs(in []KEYBDINPUT_INPUT) error {
	if len(in) == 0 {
		return nil
	}
	r, _, err := pSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	if int(r) != len(in) {
		return fmt.Errorf("SendInput 실패(%d/%d): %v — 관리자 권한 창에는 입력할 수 없습니다", r, len(in), err)
	}
	return nil
}

func sendCombo(keys []KeyDef) error {
	var in []KEYBDINPUT_INPUT
	for _, k := range keys {
		in = append(in, keyInput(k.VK, k.Ext, false))
	}
	for i := len(keys) - 1; i >= 0; i-- {
		in = append(in, keyInput(keys[i].VK, keys[i].Ext, true))
	}
	return sendInputs(in)
}

func sendText(s string) error {
	u, _ := syscall.UTF16FromString(s)
	var in []KEYBDINPUT_INPUT
	for _, c := range u {
		if c == 0 {
			continue
		}
		in = append(in,
			KEYBDINPUT_INPUT{typ: INPUT_KEYBOARD, wScan: c, dwFlags: KEYEVENTF_UNICODE},
			KEYBDINPUT_INPUT{typ: INPUT_KEYBOARD, wScan: c, dwFlags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP})
	}
	return sendInputs(in)
}

func shellRun(target string) error {
	file, params := SplitCommand(target)
	if file == "" {
		return fmt.Errorf("실행 대상이 비어 있습니다")
	}
	var dir *uint16
	if filepath.IsAbs(file) {
		if st, err := os.Stat(file); err == nil && !st.IsDir() {
			dir = u16(filepath.Dir(file))
		}
	}
	var pParams uintptr
	if params != "" {
		pParams = ptr(u16(params))
	}
	r, _, _ := pShellExecuteW.Call(0, 0, ptr(u16(file)), pParams, ptr(dir), SW_SHOWNORMAL)
	if r <= 32 {
		return fmt.Errorf("실행 실패(코드 %d): %s", r, file)
	}
	return nil
}

// runAction: 별도 고루틴에서 실행 (GUI 멈춤 방지). 결과는 logf로 보고
func runAction(a Action, who string, delay time.Duration, logf func(string)) {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		pCoInitializeEx.Call(0, 0x2|0x4) // APARTMENTTHREADED | DISABLE_OLE1DDE
		defer pCoUninitialize.Call()
		if delay > 0 {
			time.Sleep(delay)
		}
		var err error
		switch a.Type {
		case ActRun:
			err = shellRun(a.Target)
		case ActMacro:
			var steps []Step
			steps, err = ParseMacro(a.Target)
			if err == nil {
				for _, s := range steps {
					switch s.Op {
					case "key":
						err = sendCombo(s.Keys)
					case "text":
						err = sendText(s.Arg)
					case "wait":
						time.Sleep(time.Duration(s.Ms) * time.Millisecond)
					case "run":
						err = shellRun(s.Arg)
					}
					if err != nil {
						break
					}
					time.Sleep(15 * time.Millisecond)
				}
			}
		default:
			return
		}
		if err != nil {
			logf(fmt.Sprintf("  ✖ %s 동작 오류: %v", who, err))
		} else {
			logf(fmt.Sprintf("  ✔ %s 동작 완료", who))
		}
	}()
}

// ---- 자동 실행 (HKCU\...\Run) ----

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func autostartEnabled() bool {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, u16(runKeyPath), 0, syscall.KEY_QUERY_VALUE, &k) != nil {
		return false
	}
	defer syscall.RegCloseKey(k)
	var typ, n uint32
	return syscall.RegQueryValueEx(k, u16(AppName), nil, &typ, nil, &n) == nil
}

func setAutostart(on bool) error {
	var k syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, u16(runKeyPath), 0, syscall.KEY_SET_VALUE, &k); err != nil {
		return err
	}
	defer syscall.RegCloseKey(k)
	if !on {
		r, _, _ := pRegDeleteValueW.Call(uintptr(k), ptr(u16(AppName)))
		if r != 0 && r != 2 { // 2 = 이미 없음
			return syscall.Errno(r)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	val, _ := syscall.UTF16FromString(`"` + exe + `" --tray`)
	r, _, _ := pRegSetValueExW.Call(uintptr(k), ptr(u16(AppName)), 0, 1 /*REG_SZ*/, uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

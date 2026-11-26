package main

import (
	"fmt"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

type HidDevice struct {
	Handle       uintptr
	Path         string
	VID, PID     uint16
	Page, Usage  uint16
	Product      string
	Manufacturer string
}

func (d *HidDevice) Key() string { return strings.ToLower(d.Path) }

func pageName(p uint16) string {
	switch {
	case p == 0x01:
		return "Generic Desktop"
	case p == 0x0B:
		return "Telephony"
	case p == 0x0C:
		return "Consumer"
	case p == 0x0D:
		return "Digitizer"
	case p == 0x20:
		return "Sensor"
	case p == 0x84 || p == 0x85:
		return "Power"
	case p >= 0xFF00:
		return "Vendor"
	}
	return "Page"
}

func (d *HidDevice) Label() string {
	name := d.Product
	if name == "" {
		name = "(이름 없음)"
	}
	return fmt.Sprintf("%04X:%04X  %s 0x%04X/0x%04X  %s", d.VID, d.PID, pageName(d.Page), d.Page, d.Usage, name)
}

func (d *HidDevice) Short() string {
	name := d.Product
	if name == "" {
		name = "?"
	}
	return fmt.Sprintf("%04X:%04X %s/%02X %s", d.VID, d.PID, pageName(d.Page), d.Usage, name)
}

func rawDeviceName(h uintptr) string {
	var n uint32
	pGetRawInputDeviceInfoW.Call(h, RIDI_DEVICENAME, 0, uintptr(unsafe.Pointer(&n)))
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetRawInputDeviceInfoW.Call(h, RIDI_DEVICENAME, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	return syscall.UTF16ToString(buf)
}

func hidStrings(path string) (product, manufacturer string) {
	h, err := syscall.CreateFile(u16(path), 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return "", ""
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 128)
	if r, _, _ := pHidD_GetProductString.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)*2)); r != 0 {
		product = strings.TrimSpace(syscall.UTF16ToString(buf))
	}
	buf2 := make([]uint16, 128)
	if r, _, _ := pHidD_GetManufacturerString.Call(uintptr(h), uintptr(unsafe.Pointer(&buf2[0])), uintptr(len(buf2)*2)); r != 0 {
		manufacturer = strings.TrimSpace(syscall.UTF16ToString(buf2))
	}
	return
}

func queryDevice(h uintptr) *HidDevice {
	var info RID_DEVICE_INFO_HID
	info.cbSize = uint32(unsafe.Sizeof(info))
	sz := info.cbSize
	r, _, _ := pGetRawInputDeviceInfoW.Call(h, RIDI_DEVICEINFO, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&sz)))
	if int32(r) <= 0 || info.dwType != RIM_TYPEHID {
		return nil
	}
	d := &HidDevice{
		Handle: h,
		Path:   rawDeviceName(h),
		VID:    uint16(info.dwVendorId),
		PID:    uint16(info.dwProductId),
		Page:   info.usUsagePage,
		Usage:  info.usUsage,
	}
	d.Product, d.Manufacturer = hidStrings(d.Path)
	return d
}

// enumHidDevices: Raw Input이 아는 HID(키보드/마우스 제외) 최상위 컬렉션 전부
func enumHidDevices() []*HidDevice {
	var n uint32
	sz := uint32(unsafe.Sizeof(RAWINPUTDEVICELIST{}))
	pGetRawInputDeviceList.Call(0, uintptr(unsafe.Pointer(&n)), uintptr(sz))
	if n == 0 {
		return nil
	}
	list := make([]RAWINPUTDEVICELIST, n+8)
	n = uint32(len(list))
	r, _, _ := pGetRawInputDeviceList.Call(uintptr(unsafe.Pointer(&list[0])), uintptr(unsafe.Pointer(&n)), uintptr(sz))
	cnt := int(int32(r))
	if cnt <= 0 {
		return nil
	}
	var out []*HidDevice
	for _, e := range list[:cnt] {
		if e.dwType != RIM_TYPEHID {
			continue
		}
		if d := queryDevice(e.hDevice); d != nil {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.VID != b.VID {
			return a.VID < b.VID
		}
		if a.PID != b.PID {
			return a.PID < b.PID
		}
		if a.Page != b.Page {
			return a.Page < b.Page
		}
		return a.Usage < b.Usage
	})
	return out
}

// registerRawInput: 발견된 모든 (UsagePage, Usage) 쌍을 백그라운드 수신(INPUTSINK)으로 등록
// 터치패드/터치스크린(Digitizer, 0x0D)은 신호가 너무 많아 제외
func registerRawInput(hwnd uintptr, devs []*HidDevice) (int, error) {
	seen := map[[2]uint16]bool{}
	var regs []RAWINPUTDEVICE
	for _, d := range devs {
		k := [2]uint16{d.Page, d.Usage}
		if seen[k] || d.Page == 0x0D {
			continue
		}
		seen[k] = true
		regs = append(regs, RAWINPUTDEVICE{usUsagePage: d.Page, usUsage: d.Usage, dwFlags: RIDEV_INPUTSINK | RIDEV_DEVNOTIFY, hwndTarget: hwnd})
	}
	if len(regs) == 0 {
		return 0, nil
	}
	ok := 0
	var lastErr error
	// 한 번에 등록하다 하나가 실패하면 전부 실패하므로 하나씩 등록
	for i := range regs {
		r, _, err := pRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&regs[i])), 1, unsafe.Sizeof(regs[i]))
		if r != 0 {
			ok++
		} else {
			lastErr = fmt.Errorf("0x%04X/0x%04X 등록 실패: %v", regs[i].usUsagePage, regs[i].usUsage, err)
		}
	}
	return ok, lastErr
}

// readRawHID: WM_INPUT의 lParam에서 HID 리포트들을 꺼낸다
func readRawHID(lparam uintptr) (hDevice uintptr, reports [][]byte) {
	const hdrSize = 24 // RAWINPUTHEADER (x64)
	var size uint32
	pGetRawInputData.Call(lparam, RID_INPUT, 0, uintptr(unsafe.Pointer(&size)), hdrSize)
	if size < hdrSize+8 || size > 1<<20 {
		return 0, nil
	}
	buf := make([]byte, size)
	r, _, _ := pGetRawInputData.Call(lparam, RID_INPUT, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), hdrSize)
	if int32(r) <= 0 {
		return 0, nil
	}
	typ := *(*uint32)(unsafe.Pointer(&buf[0]))
	if typ != RIM_TYPEHID {
		return 0, nil
	}
	hDevice = *(*uintptr)(unsafe.Pointer(&buf[8]))
	sizeHid := int(*(*uint32)(unsafe.Pointer(&buf[24])))
	count := int(*(*uint32)(unsafe.Pointer(&buf[28])))
	data := buf[32:]
	if sizeHid <= 0 || count <= 0 {
		return hDevice, nil
	}
	for i := 0; i < count; i++ {
		s, e := i*sizeHid, (i+1)*sizeHid
		if e > len(data) {
			break
		}
		reports = append(reports, clone(data[s:e]))
	}
	return hDevice, reports
}

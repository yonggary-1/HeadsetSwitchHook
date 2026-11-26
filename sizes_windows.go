package main

import "unsafe"

// 컴파일 타임 구조체 크기 검증 (x64 Windows SDK 기준). 크기가 다르면 빌드 실패.
const (
	_ = uint(unsafe.Sizeof(NOTIFYICONDATAW{})-976) + uint(976-unsafe.Sizeof(NOTIFYICONDATAW{}))
	_ = uint(unsafe.Sizeof(KEYBDINPUT_INPUT{})-40) + uint(40-unsafe.Sizeof(KEYBDINPUT_INPUT{}))
	_ = uint(unsafe.Sizeof(RAWINPUTDEVICE{})-16) + uint(16-unsafe.Sizeof(RAWINPUTDEVICE{}))
	_ = uint(unsafe.Sizeof(RAWINPUTDEVICELIST{})-16) + uint(16-unsafe.Sizeof(RAWINPUTDEVICELIST{}))
	_ = uint(unsafe.Sizeof(RID_DEVICE_INFO_HID{})-32) + uint(32-unsafe.Sizeof(RID_DEVICE_INFO_HID{}))
	_ = uint(unsafe.Sizeof(TCITEMW{})-40) + uint(40-unsafe.Sizeof(TCITEMW{}))
	_ = uint(unsafe.Sizeof(OPENFILENAMEW{})-152) + uint(152-unsafe.Sizeof(OPENFILENAMEW{}))
	_ = uint(unsafe.Sizeof(WNDCLASSEXW{})-80) + uint(80-unsafe.Sizeof(WNDCLASSEXW{}))
	_ = uint(unsafe.Sizeof(MSG{})-48) + uint(48-unsafe.Sizeof(MSG{}))
	_ = uint(unsafe.Sizeof(NMHDR{})-24) + uint(24-unsafe.Sizeof(NMHDR{}))
)

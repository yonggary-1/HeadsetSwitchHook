package main

import (
	"fmt"
	"strconv"
	"strings"
)

// 매크로 문법 (세미콜론으로 단계 구분, 텍스트 안의 세미콜론은 \; 로)
//   key ctrl+shift+m     키 조합 누르기
//   text 안녕하세요        문자열 입력(유니코드)
//   wait 200             200ms 대기
//   run notepad.exe      프로그램/파일/URL 실행
// 예) key ctrl+c; wait 100; run "C:\Tools\a.exe" --x; text 끝\;

type Step struct {
	Op   string // key, text, wait, run
	Arg  string
	Keys []KeyDef // key 단계: 앞쪽은 수식키, 마지막이 주 키
	Ms   int
}

type KeyDef struct {
	VK  uint16
	Ext bool
}

var keyTable = map[string]KeyDef{
	"enter": {0x0D, false}, "esc": {0x1B, false}, "escape": {0x1B, false}, "tab": {0x09, false},
	"space": {0x20, false}, "backspace": {0x08, false}, "bksp": {0x08, false},
	"delete": {0x2E, true}, "del": {0x2E, true}, "insert": {0x2D, true}, "ins": {0x2D, true},
	"home": {0x24, true}, "end": {0x23, true}, "pgup": {0x21, true}, "pageup": {0x21, true},
	"pgdn": {0x22, true}, "pagedown": {0x22, true},
	"up": {0x26, true}, "down": {0x28, true}, "left": {0x25, true}, "right": {0x27, true},
	"ctrl": {0x11, false}, "control": {0x11, false}, "shift": {0x10, false}, "alt": {0x12, false},
	"win": {0x5B, true}, "apps": {0x5D, true}, "menu": {0x5D, true},
	"printscreen": {0x2C, false}, "prtsc": {0x2C, false}, "capslock": {0x14, false}, "numlock": {0x90, true},
	"scrolllock": {0x91, false}, "pause": {0x13, false},
	"volup": {0xAF, true}, "voldown": {0xAE, true}, "mute": {0xAD, true},
	"playpause": {0xB3, true}, "next": {0xB0, true}, "prev": {0xB1, true}, "stop": {0xB2, true},
	"hangul": {0x15, false}, "hanja": {0x19, false},
	"minus": {0xBD, false}, "plus": {0xBB, false}, "equals": {0xBB, false}, "comma": {0xBC, false},
	"period": {0xBE, false}, "slash": {0xBF, false}, "semicolon": {0xBA, false},
}

var modifierVK = map[uint16]bool{0x11: true, 0x10: true, 0x12: true, 0x5B: true}

func lookupKey(name string) (KeyDef, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	if k, ok := keyTable[n]; ok {
		return k, true
	}
	if len(n) == 1 {
		c := n[0]
		if c >= 'a' && c <= 'z' {
			return KeyDef{uint16(c - 'a' + 'A'), false}, true
		}
		if c >= '0' && c <= '9' {
			return KeyDef{uint16(c), false}, true
		}
	}
	if len(n) >= 2 && n[0] == 'f' {
		if v, err := strconv.Atoi(n[1:]); err == nil && v >= 1 && v <= 24 {
			return KeyDef{uint16(0x70 + v - 1), false}, true
		}
	}
	return KeyDef{}, false
}

func parseCombo(s string) ([]KeyDef, error) {
	parts := strings.Split(s, "+")
	var keys []KeyDef
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			return nil, fmt.Errorf("키 조합 형식 오류: %q", s)
		}
		k, ok := lookupKey(p)
		if !ok {
			return nil, fmt.Errorf("알 수 없는 키: %q", strings.TrimSpace(p))
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func splitSteps(s string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) && s[i+1] == ';' {
			cur.WriteByte(';')
			i++
			continue
		}
		if c == ';' || c == '\n' {
			out = append(out, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	out = append(out, cur.String())
	return out
}

func ParseMacro(s string) ([]Step, error) {
	var steps []Step
	for idx, raw := range splitSteps(s) {
		line := strings.TrimLeft(raw, " \t\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		op, arg := line, ""
		if i := strings.IndexAny(line, " \t"); i >= 0 {
			op, arg = line[:i], line[i+1:]
		}
		op = strings.ToLower(op)
		st := Step{Op: op, Arg: arg}
		switch op {
		case "key":
			keys, err := parseCombo(strings.TrimSpace(arg))
			if err != nil {
				return nil, fmt.Errorf("%d번째 단계: %v", idx+1, err)
			}
			st.Keys = keys
		case "text":
			if arg == "" {
				return nil, fmt.Errorf("%d번째 단계: text 뒤에 입력할 문자열이 없습니다", idx+1)
			}
		case "wait":
			v, err := strconv.Atoi(strings.TrimSpace(arg))
			if err != nil || v < 0 || v > 60000 {
				return nil, fmt.Errorf("%d번째 단계: wait 값은 0~60000(ms)이어야 합니다", idx+1)
			}
			st.Ms = v
		case "run":
			if strings.TrimSpace(arg) == "" {
				return nil, fmt.Errorf("%d번째 단계: run 뒤에 실행할 대상이 없습니다", idx+1)
			}
			st.Arg = strings.TrimSpace(arg)
		default:
			return nil, fmt.Errorf("%d번째 단계: 알 수 없는 명령 %q (key/text/wait/run)", idx+1, op)
		}
		steps = append(steps, st)
	}
	if len(steps) == 0 {
		return nil, fmt.Errorf("매크로가 비어 있습니다")
	}
	return steps, nil
}

// SplitCommand: `"C:\a b\x.exe" --arg` → ("C:\a b\x.exe", "--arg")
// 따옴표가 없으면 첫 공백 전까지를 실행 대상으로 본다.
func SplitCommand(s string) (file, params string) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, `"`) {
		if j := strings.Index(s[1:], `"`); j >= 0 {
			return s[1 : j+1], strings.TrimSpace(s[j+2:])
		}
		return strings.Trim(s, `"`), ""
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i], strings.TrimSpace(s[i+1:])
	}
	return s, ""
}

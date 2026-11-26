package main

import (
	"bytes"
	"encoding/hex"
	"strings"
)

// 버튼 학습 로직 (OS 독립)
//
// 1) 첫 신호가 온 장치를 대상으로 정함 → 1.5초 동안 같은 장치/같은 리포트 ID 신호를 모음
// 2) 서로 다른 값이 2개 이상이면 "순간형"(눌림 값/뗌 값이 따로 옴): 마스크 = 눌림 XOR 뗌
// 3) 값이 1개뿐이면 "토글형" 후보 → 한 번 더 누르게 해서 두 번째 값과 비교해 마스크 산출

const (
	LIdle = iota
	LWaitFirst
	LCollect
	LWaitSecond
)

const (
	KindMomentary = "momentary"
	KindToggle    = "toggle"
)

type LearnEvent int

const (
	EvNone LearnEvent = iota
	EvBeginCollect
	EvNeedSecond
	EvDone
	EvFail
)

type LearnResult struct {
	Dev     string
	Kind    string
	Pattern []byte // 순간형: 눌림 리포트 / 토글형: 마지막 상태 리포트
	Mask    []byte
	State   []byte // 토글형: 마지막 마스크 상태
}

type Learner struct {
	Phase  int
	Filter string
	Dev    string
	Seq    [][]byte
	Result *LearnResult
}

func (l *Learner) Start(filter string) {
	*l = Learner{Phase: LWaitFirst, Filter: filter}
}

func (l *Learner) Cancel() { *l = Learner{} }

func (l *Learner) sameStream(dev string, r []byte) bool {
	if dev != l.Dev || len(l.Seq) == 0 {
		return false
	}
	f := l.Seq[0]
	return len(r) == len(f) && len(r) > 0 && r[0] == f[0]
}

func (l *Learner) Feed(dev string, r []byte) LearnEvent {
	if len(r) == 0 {
		return EvNone
	}
	switch l.Phase {
	case LWaitFirst:
		if l.Filter != "" && dev != l.Filter {
			return EvNone
		}
		l.Dev = dev
		l.Seq = [][]byte{clone(r)}
		l.Phase = LCollect
		return EvBeginCollect
	case LCollect:
		if !l.sameStream(dev, r) {
			return EvNone
		}
		if !bytes.Equal(r, l.Seq[len(l.Seq)-1]) {
			l.Seq = append(l.Seq, clone(r))
		}
	case LWaitSecond:
		if !l.sameStream(dev, r) {
			return EvNone
		}
		if !bytes.Equal(r, l.Seq[0]) {
			m := xorBytes(l.Seq[0], r)
			l.Result = &LearnResult{Dev: l.Dev, Kind: KindToggle, Pattern: clone(r), Mask: m, State: andBytes(r, m)}
			l.Phase = LIdle
			return EvDone
		}
	}
	return EvNone
}

// CollectDone: 수집 시간이 끝났을 때 호출
func (l *Learner) CollectDone() LearnEvent {
	if l.Phase != LCollect {
		return EvNone
	}
	if len(l.Seq) >= 2 {
		p, r := l.Seq[0], l.Seq[1]
		m := xorBytes(p, r)
		l.Result = &LearnResult{Dev: l.Dev, Kind: KindMomentary, Pattern: clone(p), Mask: m}
		l.Phase = LIdle
		return EvDone
	}
	l.Phase = LWaitSecond
	return EvNeedSecond
}

// ---- 리포트 매칭 ----

func maskedEqual(r, pattern, mask []byte) bool {
	if len(r) != len(pattern) || len(mask) != len(r) || len(r) == 0 || r[0] != pattern[0] {
		return false
	}
	for i := 1; i < len(r); i++ {
		if r[i]&mask[i] != pattern[i]&mask[i] {
			return false
		}
	}
	return true
}

// sameLayout: 같은 리포트(길이, 리포트 ID)인지
func sameLayout(r, pattern []byte) bool {
	return len(r) == len(pattern) && len(r) > 0 && r[0] == pattern[0]
}

// ---- 바이트 유틸 ----

func clone(b []byte) []byte { return append([]byte(nil), b...) }

func xorBytes(a, b []byte) []byte {
	out := make([]byte, len(a))
	for i := range a {
		if i < len(b) {
			out[i] = a[i] ^ b[i]
		}
	}
	if len(out) > 0 {
		out[0] = 0 // 리포트 ID 바이트는 마스크에서 제외(별도 비교)
	}
	return out
}

func andBytes(a, m []byte) []byte {
	out := make([]byte, len(a))
	for i := range a {
		if i < len(m) {
			out[i] = a[i] & m[i]
		}
	}
	return out
}

func hexSpaced(b []byte) string {
	var sb strings.Builder
	for i, v := range b {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(strings.ToUpper(hex.EncodeToString([]byte{v})))
	}
	return sb.String()
}

func parseHex(s string) []byte {
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		return nil
	}
	return b
}

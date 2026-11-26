package main

import (
	"bytes"
	"testing"
)

// 가짜 스케줄러: 시작된 타이머를 기록, 테스트가 수동으로 만료시킴
type fakeSched struct{ on map[[2]int]bool }

func (f *fakeSched) Start(id int, k TimerKind, ms int) { f.on[[2]int{id, int(k)}] = true }
func (f *fakeSched) Stop(id int, k TimerKind)          { delete(f.on, [2]int{id, int(k)}) }

func newTestEngine() (*Engine, *fakeSched, *[]Gesture) {
	fs := &fakeSched{on: map[[2]int]bool{}}
	var got []Gesture
	e := NewEngine(fs, func(id int, g Gesture) { got = append(got, g) }, 600, 350)
	return e, fs, &got
}

func expire(e *Engine, fs *fakeSched, id int, k TimerKind) {
	if fs.on[[2]int{id, int(k)}] {
		fs.Stop(id, k)
		e.OnTimer(id, k)
	}
}

var mom = ButtonCaps{LongCapable: true}

func TestSingle(t *testing.T) {
	e, fs, got := newTestEngine()
	e.Down(1, mom)
	e.Up(1, mom)
	if len(*got) != 0 {
		t.Fatal("1회는 간격 대기 후 발동되어야 함")
	}
	expire(e, fs, 1, TSingle)
	if len(*got) != 1 || (*got)[0] != GSingle {
		t.Fatalf("got %v", *got)
	}
}

func TestDouble(t *testing.T) {
	e, fs, got := newTestEngine()
	e.Down(1, mom)
	e.Up(1, mom)
	e.Down(1, mom)
	e.Up(1, mom)
	expire(e, fs, 1, TSingle)
	if len(*got) != 1 || (*got)[0] != GDouble {
		t.Fatalf("got %v", *got)
	}
}

func TestLong(t *testing.T) {
	e, fs, got := newTestEngine()
	e.Down(1, mom)
	expire(e, fs, 1, TLong)
	e.Up(1, mom)
	expire(e, fs, 1, TSingle)
	if len(*got) != 1 || (*got)[0] != GLong {
		t.Fatalf("got %v", *got)
	}
}

func TestImmediate(t *testing.T) {
	e, _, got := newTestEngine()
	c := ButtonCaps{LongCapable: true, Immediate: true}
	e.Down(1, c)
	e.Up(1, c)
	if len(*got) != 1 || (*got)[0] != GSingle {
		t.Fatalf("got %v", *got)
	}
}

func TestToggleClicks(t *testing.T) {
	e, fs, got := newTestEngine()
	tg := ButtonCaps{}
	e.Click(1, tg)
	e.Click(1, tg)
	expire(e, fs, 1, TSingle)
	e.Click(1, tg)
	expire(e, fs, 1, TSingle)
	if len(*got) != 2 || (*got)[0] != GDouble || (*got)[1] != GSingle {
		t.Fatalf("got %v", *got)
	}
	if fs.on[[2]int{1, int(TLong)}] {
		t.Fatal("토글형은 길게 타이머가 없어야 함")
	}
}

func TestLearnMomentary(t *testing.T) {
	var l Learner
	l.Start("")
	if l.Feed("devA", []byte{1, 0x04, 0}) != EvBeginCollect {
		t.Fatal("collect 시작 안 됨")
	}
	l.Feed("devB", []byte{1, 0xFF, 0}) // 다른 장치 무시
	l.Feed("devA", []byte{1, 0x04, 0}) // 반복 무시
	l.Feed("devA", []byte{1, 0x00, 0})
	if l.CollectDone() != EvDone || l.Result.Kind != KindMomentary {
		t.Fatalf("%+v", l.Result)
	}
	r := l.Result
	if !bytes.Equal(r.Mask, []byte{0, 0x04, 0}) {
		t.Fatalf("mask %v", r.Mask)
	}
	if !maskedEqual([]byte{1, 0x05, 0}, r.Pattern, r.Mask) {
		t.Fatal("다른 비트가 섞여도 눌림으로 판정해야 함")
	}
	if maskedEqual([]byte{1, 0x01, 0}, r.Pattern, r.Mask) {
		t.Fatal("해당 비트가 없으면 눌림이 아님")
	}
	if maskedEqual([]byte{2, 0x04, 0}, r.Pattern, r.Mask) {
		t.Fatal("리포트 ID가 다르면 불일치")
	}
}

func TestLearnToggle(t *testing.T) {
	var l Learner
	l.Start("devA")
	l.Feed("devB", []byte{0, 1})
	if l.Phase != LWaitFirst {
		t.Fatal("필터 밖 장치는 무시해야 함")
	}
	l.Feed("devA", []byte{0, 0x01})
	if l.CollectDone() != EvNeedSecond {
		t.Fatal("두 번째 누름 요청해야 함")
	}
	if l.Feed("devA", []byte{0, 0x00}) != EvDone || l.Result.Kind != KindToggle {
		t.Fatal("토글 학습 실패")
	}
	if !bytes.Equal(l.Result.Mask, []byte{0, 1}) || !bytes.Equal(l.Result.State, []byte{0, 0}) {
		t.Fatalf("%+v", l.Result)
	}
}

func TestMacroParse(t *testing.T) {
	s, err := ParseMacro(`key ctrl+shift+m; wait 100; text 안녕\;하세요; run "C:\a b\x.exe" --y`)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 4 || len(s[0].Keys) != 3 || s[0].Keys[2].VK != 'M' || s[1].Ms != 100 || s[2].Arg != "안녕;하세요" {
		t.Fatalf("%+v", s)
	}
	f, p := SplitCommand(s[3].Arg)
	if f != `C:\a b\x.exe` || p != "--y" {
		t.Fatalf("%q %q", f, p)
	}
	if _, err := ParseMacro("key ctrl+nope"); err == nil {
		t.Fatal("잘못된 키는 오류여야 함")
	}
	if _, err := ParseMacro("jump 3"); err == nil {
		t.Fatal("잘못된 명령은 오류여야 함")
	}
	if k, _ := lookupKey("F12"); k.VK != 0x7B {
		t.Fatal("F12")
	}
}

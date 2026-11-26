package main

// 제스처 판정 엔진 (OS 독립 로직 — 타이머는 Scheduler 인터페이스로 주입)

type Gesture int

const (
	GSingle Gesture = iota
	GDouble
	GLong
)

var gestureLabels = [3]string{"1회 누름", "2회 누름", "길게 누름"}

func (g Gesture) Label() string { return gestureLabels[g] }

type TimerKind int

const (
	TLong TimerKind = iota
	TSingle
)

// Scheduler: 버튼 id + 종류별로 1회성 타이머를 시작/정지한다.
type Scheduler interface {
	Start(id int, k TimerKind, ms int)
	Stop(id int, k TimerKind)
}

// ButtonCaps: 버튼별 판정 방식
//
//	LongCapable: 눌림/뗌이 따로 오는 순간형 버튼이라 길게 누름 판정 가능
//	Immediate:   2회 누름 동작이 없고 다른 동작이 하나라도 있으면 1회 누름을 지연 없이 즉시 발동
type ButtonCaps struct {
	LongCapable bool
	Immediate   bool
}

type gstate struct {
	down      bool
	longFired bool
	clicks    int
}

type Engine struct {
	Sched    Scheduler
	Fire     func(id int, g Gesture)
	LongMs   int
	DoubleMs int
	st       map[int]*gstate
}

func NewEngine(s Scheduler, fire func(int, Gesture), longMs, doubleMs int) *Engine {
	return &Engine{Sched: s, Fire: fire, LongMs: longMs, DoubleMs: doubleMs, st: map[int]*gstate{}}
}

func (e *Engine) state(id int) *gstate {
	s, ok := e.st[id]
	if !ok {
		s = &gstate{}
		e.st[id] = s
	}
	return s
}

func (e *Engine) Reset(id int) {
	e.Sched.Stop(id, TLong)
	e.Sched.Stop(id, TSingle)
	delete(e.st, id)
}

func (e *Engine) Down(id int, c ButtonCaps) {
	s := e.state(id)
	if s.down {
		return
	}
	s.down = true
	s.longFired = false
	if c.LongCapable {
		e.Sched.Start(id, TLong, e.LongMs)
	}
}

func (e *Engine) Up(id int, c ButtonCaps) {
	s := e.state(id)
	if !s.down {
		return
	}
	s.down = false
	e.Sched.Stop(id, TLong)
	if s.longFired {
		s.longFired = false
		return
	}
	s.clicks++
	if c.Immediate {
		s.clicks = 0
		e.Fire(id, GSingle)
		return
	}
	if s.clicks >= 2 {
		e.Sched.Stop(id, TSingle)
		s.clicks = 0
		e.Fire(id, GDouble)
		return
	}
	e.Sched.Start(id, TSingle, e.DoubleMs)
}

// Click: 토글형 버튼(누를 때마다 신호 1개)용 — 눌림+뗌을 한 번에 처리
func (e *Engine) Click(id int, c ButtonCaps) {
	c.LongCapable = false
	e.Down(id, c)
	e.Up(id, c)
}

func (e *Engine) OnTimer(id int, k TimerKind) {
	s := e.state(id)
	switch k {
	case TLong:
		if s.down && !s.longFired {
			s.longFired = true
			s.clicks = 0
			e.Sched.Stop(id, TSingle)
			e.Fire(id, GLong)
		}
	case TSingle:
		if s.clicks >= 1 {
			s.clicks = 0
			e.Fire(id, GSingle)
		}
	}
}

package engine

import (
	"testing"

	"picoled/pixel"
	"picoled/protocol"
)

func frame(n int, r, g, b byte) []byte {
	out := make([]byte, n*3)
	for i := 0; i < n; i++ {
		out[i*3], out[i*3+1], out[i*3+2] = r, g, b
	}
	return out
}

func TestRawBasic(t *testing.T) {
	e := newE(t)
	e.SetEffect("solid", nil)
	e.PushRaw(0, frame(5, 10, 20, 30)) // shorter than strip
	if e.Effect() != "raw" || !e.RawActive() {
		t.Fatal("not in raw mode")
	}
	f := e.Step(0.02)
	if f[0] != pixel.RGB(10, 20, 30) || f[4] != pixel.RGB(10, 20, 30) || f[5] != pixel.Black || f[29] != pixel.Black {
		t.Errorf("%v %v", f[0], f[5])
	}
	// longer than strip is truncated without panic
	e.PushRaw(1, frame(500, 1, 1, 1))
	e.Step(0.02)
	st := e.RawStats()
	if st.Frames != 2 || st.Gaps != 0 || st.LastSeq != 1 {
		t.Errorf("%+v", st)
	}
	e.PushRaw(5, frame(1, 0, 0, 0))
	if st := e.RawStats(); st.Gaps != 1 {
		t.Errorf("%+v", st)
	}
	if !e.ExitRaw() || e.RawActive() || e.Effect() != "solid" || e.ExitRaw() {
		t.Error("exit raw")
	}
}

func TestRawInterpolation(t *testing.T) {
	e := newE(t)
	e.RawTimeout = 0
	// host at 10fps (every 5 ticks)
	e.PushRaw(0, frame(30, 0, 0, 0))
	run(e, 0.1)
	e.PushRaw(1, frame(30, 100, 0, 0))
	run(e, 0.1)
	e.PushRaw(2, frame(30, 200, 0, 0)) // interval estimate now 0.1s
	f := e.Step(0.05)
	if f[0].R < 140 || f[0].R > 160 {
		t.Errorf("mid interpolation %v", f[0])
	}
	f = e.Step(0.05)
	if f[0].R != 200 {
		t.Errorf("end interpolation %v", f[0])
	}
	f = e.Step(0.5) // overdue: hold last frame
	if f[0].R != 200 {
		t.Errorf("hold %v", f[0])
	}
	e.RawInterpolate = false
	e.PushRaw(3, frame(30, 50, 0, 0))
	if f := e.Step(0.001); f[0].R != 50 {
		t.Errorf("no interpolation should show latest %v", f[0])
	}
}

func TestRawLatestWinsWithinTick(t *testing.T) {
	e := newE(t)
	e.PushRaw(0, frame(30, 1, 0, 0))
	e.Step(0.02)
	e.PushRaw(1, frame(30, 2, 0, 0))
	e.PushRaw(2, frame(30, 3, 0, 0)) // same tick
	e.Step(0.02)
	e.PushRaw(3, frame(30, 4, 0, 0))
	f := e.Step(0.02)
	// interval ~0.02 so t=1: shows latest
	if f[0].R != 4 {
		t.Errorf("%v", f[0])
	}
	if st := e.RawStats(); st.Frames != 4 || st.Gaps != 0 {
		t.Errorf("%+v", st)
	}
}

func TestRawTimeoutFallbacks(t *testing.T) {
	e := newE(t)
	e.RawTimeout = 0.5
	var got []string
	e.OnRawTimeout = func(now string) { got = append(got, now) }
	e.SetEffect("breathe", nil)
	e.PushRaw(0, frame(30, 1, 1, 1))
	run(e, 0.4)
	if !e.RawActive() {
		t.Fatal("timed out early")
	}
	run(e, 0.2)
	if e.RawActive() || e.Effect() != "breathe" || len(got) != 1 || got[0] != "breathe" {
		t.Errorf("%v %s %v", e.RawActive(), e.Effect(), got)
	}

	e.RawFallback = FallbackOff
	e.PushRaw(0, frame(30, 1, 1, 1))
	run(e, 0.6)
	if e.Effect() != "off" || e.BaseEffect() != "off" {
		t.Errorf("%s", e.Effect())
	}

	e.RawTimeout = 0
	e.PushRaw(0, frame(30, 1, 1, 1))
	run(e, 10)
	if !e.RawActive() {
		t.Error("timeout 0 must wait forever")
	}
}

func TestRawEndsOnEffectCommands(t *testing.T) {
	e := newE(t)
	e.PushRaw(0, frame(30, 1, 1, 1))
	e.SetEffect("solid", nil)
	if e.RawActive() {
		t.Error("SetEffect should exit raw")
	}
	e.PushRaw(0, frame(30, 1, 1, 1))
	e.SetTemporary("breathe", nil, 1, 0)
	if e.RawActive() || e.Effect() != "breathe" {
		t.Error("SetTemporary should exit raw")
	}
}

func TestRawViaProtocolEncode(t *testing.T) {
	e := newE(t)
	fr := protocol.EncodeFrame(9, frame(3, 7, 8, 9))
	e.PushRaw(fr[1], fr[protocol.FrameHeader:len(fr)-1])
	if f := e.Step(0.02); f[2] != pixel.RGB(7, 8, 9) || f[3] != pixel.Black {
		t.Errorf("%v", f[:4])
	}
}

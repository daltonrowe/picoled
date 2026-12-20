// Package app ties the protocol, engine and strip output together. It is
// hardware independent: the firmware and the host simulator each supply a
// transport writer and a pixel output.
package app

import (
	"image/color"
	"time"

	"picoled/effects"
	"picoled/engine"
	"picoled/persist"
	"picoled/pixel"
	"picoled/protocol"
)

// Output receives finished frames. ws2812.Device satisfies it.
type Output interface {
	WriteColors([]color.RGBA) error
}

// Config sizes and labels the application.
type Config struct {
	Version     string
	MaxLEDs     int
	DefaultLEDs int
	FPS         int
	Effect      string
}

// App is the firmware's brain.
type App struct {
	Engine *engine.Engine
	Status StatusLED

	cfg    Config
	framer protocol.Framer
	send   func([]byte)
	out    Output
	last   time.Time
	// rawErrors counts dropped messages (bad checksum, oversize...).
	rawErrors uint32

	store    persist.Store
	restored bool
}

// New wires an App. send writes bytes to the host, out drives the strip,
// setLED drives the status indicator (may be nil), store holds the saved
// configuration (may be nil). A valid saved configuration is applied.
func New(cfg Config, send func([]byte), out Output, setLED func(bool), store persist.Store) (*App, error) {
	eng, err := engine.New(cfg.MaxLEDs, cfg.DefaultLEDs, cfg.Effect)
	if err != nil {
		return nil, err
	}
	a := &App{Engine: eng, cfg: cfg, send: send, out: out}
	a.Status.Set = setLED
	eng.OnTempEnd = func(reason engine.EndReason, now string) {
		a.send(protocol.Event("temp_end").Str("reason", string(reason)).Str("effect", now).Bytes())
	}
	eng.OnRawTimeout = func(now string) {
		a.send(protocol.Event("raw_timeout").Str("effect", now).Bytes())
	}
	a.store = store
	if store != nil {
		if rec, err := persist.Load(store); err == nil {
			a.restored = a.apply(&rec) == nil
		}
	}
	a.framer.OnLine = a.onLine
	a.framer.OnFrame = eng.PushRaw
	a.framer.OnError = func(err error) {
		a.rawErrors++
		a.Status.Error(time.Now())
		a.send(protocol.Err("", "", err.Error()))
	}
	return a, nil
}

// Hello announces the firmware to a newly connected host.
func (a *App) Hello() {
	a.send(protocol.Event("hello").Str("version", a.cfg.Version).Bool("restored", a.restored).Bytes())
}

// Restored reports whether a saved configuration was applied at start.
func (a *App) Restored() bool { return a.restored }

// snapshot captures the current base configuration.
func (a *App) snapshot() persist.Record {
	e := a.Engine
	p := e.BaseParams()
	return persist.Record{
		Effect: e.BaseEffect(), Speed: float32(p.Speed), Period: float32(p.Period),
		Color: pixel.To3(p.Color), Color2: pixel.To3(p.Color2), Reverse: p.Reverse,
		Density: float32(p.Density), Level: float32(p.Level),
		Brightness: e.Brightness, Gamma: e.Gamma, FadeMs: uint16(e.Fade*1000 + 0.5), Len: uint16(e.Length()),
		RawTimeoutMs: uint32(e.RawTimeout*1000 + 0.5), RawFallbackOff: e.RawFallback == engine.FallbackOff,
		RawInterpolate: e.RawInterpolate,
	}
}

// apply restores a snapshot. Unknown effects or lengths are rejected and
// nothing changes.
func (a *App) apply(r *persist.Record) error {
	e := a.Engine
	if _, ok := effects.Lookup(r.Effect); !ok {
		return engine.ErrUnknownEffect
	}
	if err := e.SetLength(int(r.Len)); err != nil {
		return err
	}
	e.SetEffect(r.Effect, func(p *effects.Params) {
		p.Speed, p.Period = float64(r.Speed), float64(r.Period)
		p.Color, p.Color2 = pixel.From3(r.Color), pixel.From3(r.Color2)
		p.Reverse = r.Reverse
		p.Density, p.Level = float64(r.Density), float64(r.Level)
	})
	e.Brightness = r.Brightness
	e.Gamma = r.Gamma
	e.Fade = float64(r.FadeMs) / 1000
	e.RawTimeout = float64(r.RawTimeoutMs) / 1000
	e.RawFallback = engine.FallbackEffect
	if r.RawFallbackOff {
		e.RawFallback = engine.FallbackOff
	}
	e.RawInterpolate = r.RawInterpolate
	return nil
}

// Feed passes bytes received from the host into the protocol layer.
func (a *App) Feed(b []byte) {
	if len(b) == 0 {
		return
	}
	a.Status.Activity(time.Now())
	a.framer.Feed(b)
}

// Frame renders and outputs one frame. Call it once per tick.
func (a *App) Frame(now time.Time) {
	dt := 1.0 / float64(a.cfg.FPS)
	if !a.last.IsZero() {
		dt = now.Sub(a.last).Seconds()
		if dt > 0.1 {
			dt = 0.1
		}
	}
	a.last = now
	a.out.WriteColors(a.Engine.Step(dt))
	a.Status.Tick(now)
}

func (a *App) onLine(line []byte) {
	c, err := protocol.Parse(line)
	if err != nil {
		a.Status.Error(time.Now())
		a.send(protocol.Err("", "", err.Error()))
		return
	}
	resp := a.Handle(&c)
	if len(resp) > 0 {
		a.send(resp)
	}
}

// Handle executes a parsed command and returns the reply.
func (a *App) Handle(c *protocol.Command) []byte {
	resp, err := a.dispatch(c)
	if err != nil {
		a.Status.Error(time.Now())
		return protocol.Err(c.ID, c.Cmd, err.Error())
	}
	if resp == nil {
		return protocol.OK(c.ID, c.Cmd)
	}
	return resp.Bytes()
}

func (a *App) dispatch(c *protocol.Command) (*protocol.Builder, error) {
	e := a.Engine
	switch c.Cmd {
	case "ping":
		return nil, nil

	case "effect":
		if !c.Has(protocol.FName) {
			return nil, errMissing("name")
		}
		if err := validateParams(c); err != nil {
			return nil, err
		}
		return nil, e.SetEffect(c.Name, func(p *effects.Params) { applyParams(p, c) })

	case "off":
		return nil, e.SetEffect("off", nil)

	case "temp":
		if !c.Has(protocol.FName) {
			return nil, errMissing("name")
		}
		if !c.Has(protocol.FSeconds) && !c.Has(protocol.FLoops) {
			return nil, errMissing("seconds or loops")
		}
		if c.Has(protocol.FSeconds) && c.Seconds <= 0 {
			return nil, errRange("seconds", ">0")
		}
		if c.Has(protocol.FLoops) && c.Loops <= 0 {
			return nil, errRange("loops", ">0")
		}
		if err := validateParams(c); err != nil {
			return nil, err
		}
		return nil, e.SetTemporary(c.Name, func(p *effects.Params) { applyParams(p, c) }, c.Seconds, c.Loops)

	case "raw":
		if c.Has(protocol.FTimeout) {
			if c.Timeout < 0 || c.Timeout > 600000 {
				return nil, errRange("timeout", "0..600000")
			}
			e.RawTimeout = float64(c.Timeout) / 1000
		}
		if c.Has(protocol.FFallback) {
			switch engine.RawFallback(c.Fallback) {
			case engine.FallbackEffect, engine.FallbackOff:
				e.RawFallback = engine.RawFallback(c.Fallback)
			default:
				return nil, errRange("fallback", `"effect" or "off"`)
			}
		}
		if c.Has(protocol.FInterpolate) {
			e.RawInterpolate = c.Interpolate
		}
		if c.Has(protocol.FEnabled) && !c.Enabled {
			e.ExitRaw()
		}
		return nil, nil

	case "save":
		if a.store == nil {
			return nil, errNoStore
		}
		rec := a.snapshot()
		return nil, persist.Save(a.store, &rec)

	case "load":
		if a.store == nil {
			return nil, errNoStore
		}
		rec, err := persist.Load(a.store)
		if err != nil {
			return nil, err
		}
		return nil, a.apply(&rec)

	case "reset":
		if a.store != nil {
			if err := persist.Clear(a.store); err != nil {
				return nil, err
			}
		}
		fresh, err := engine.New(a.cfg.MaxLEDs, a.cfg.DefaultLEDs, a.cfg.Effect)
		if err != nil {
			return nil, err
		}
		fresh.OnTempEnd, fresh.OnRawTimeout = e.OnTempEnd, e.OnRawTimeout
		a.Engine = fresh
		a.framer.OnFrame = fresh.PushRaw
		return nil, nil

	case "cancel":
		had := e.Cancel()
		return protocol.NewBuilder(c.ID).Bool("ok", true).Str("cmd", c.Cmd).Bool("cancelled", had), nil

	case "fade":
		if !c.Has(protocol.FMs) {
			return nil, errMissing("ms")
		}
		if c.Ms < 0 || c.Ms > 60000 {
			return nil, errRange("ms", "0..60000")
		}
		e.Fade = float64(c.Ms) / 1000
		return nil, nil

	case "param":
		if err := validateParams(c); err != nil {
			return nil, err
		}
		applyParams(e.Params(), c)
		return nil, nil

	case "brightness":
		if !c.Has(protocol.FValue) {
			return nil, errMissing("value")
		}
		if c.Value < 0 || c.Value > 255 {
			return nil, errRange("value", "0..255")
		}
		e.Brightness = uint8(c.Value)
		return nil, nil

	case "gamma":
		if !c.Has(protocol.FEnabled) {
			return nil, errMissing("enabled")
		}
		e.Gamma = c.Enabled
		return nil, nil

	case "len":
		if !c.Has(protocol.FValue) {
			return nil, errMissing("value")
		}
		return nil, e.SetLength(int(c.Value))

	case "info":
		b := protocol.NewBuilder(c.ID).Bool("ok", true).Str("cmd", c.Cmd).
			Str("version", a.cfg.Version).
			Int("len", int64(e.Length())).
			Int("maxLen", int64(e.MaxLength())).
			Int("fps", int64(a.cfg.FPS)).
			Int("maxLine", protocol.MaxLine).
			Strs("effects", effects.Names())
		return b, nil

	case "status":
		b := protocol.NewBuilder(c.ID).Bool("ok", true).Str("cmd", c.Cmd)
		a.status(b)
		return b, nil
	}
	return nil, errUnknownCommand
}

func (a *App) status(b *protocol.Builder) {
	e := a.Engine
	b.Str("effect", e.Effect()).Str("base", e.BaseEffect())
	if name, secs, loops, active := e.Temporary(); active {
		b.Str("temp", name).Float("tempSeconds", secs).Int("tempLoops", int64(loops))
	}
	writeParams(b, e.Params())
	b.Int("brightness", int64(e.Brightness)).
		Bool("gamma", e.Gamma).
		Int("fade", int64(e.Fade*1000+0.5)).
		Int("len", int64(e.Length()))
	rs := e.RawStats()
	b.Bool("raw", e.RawActive()).
		Int("rawTimeout", int64(e.RawTimeout*1000+0.5)).
		Str("rawFallback", string(e.RawFallback)).
		Bool("rawInterpolate", e.RawInterpolate).
		Int("rawFrames", int64(rs.Frames)).
		Int("rawGaps", int64(rs.Gaps)).
		Int("rawErrors", int64(a.rawErrors)).
		Int("rawSeq", int64(rs.LastSeq)).
		Int("rawInterval", int64(rs.Interval*1000+0.5))
}

func writeParams(b *protocol.Builder, p *effects.Params) {
	b.Float("speed", p.Speed).
		Float("period", p.Period).
		Color("color", pixel.To3(p.Color)).
		Color("color2", pixel.To3(p.Color2)).
		Bool("reverse", p.Reverse).
		Float("density", p.Density).
		Float("level", p.Level)
}

// validateParams checks the tunable fields a command carries.
func validateParams(c *protocol.Command) error {
	if c.Has(protocol.FSpeed) && (c.Speed <= 0 || c.Speed > 1000) {
		return errRange("speed", ">0 and <=1000")
	}
	if c.Has(protocol.FPeriod) && (c.Period <= 0 || c.Period > 100000) {
		return errRange("period", ">0")
	}
	if c.Has(protocol.FDensity) && (c.Density < 0 || c.Density > 1) {
		return errRange("density", "0..1")
	}
	if c.Has(protocol.FLevel) && (c.Level < 0 || c.Level > 1) {
		return errRange("level", "0..1")
	}
	return nil
}

// applyParams copies the tunable fields present in c onto p.
func applyParams(p *effects.Params, c *protocol.Command) {
	if c.Has(protocol.FSpeed) {
		p.Speed = c.Speed
	}
	if c.Has(protocol.FPeriod) {
		p.Period = c.Period
	}
	if c.Has(protocol.FColor) {
		p.Color = pixel.From3(c.Color)
	}
	if c.Has(protocol.FColor2) {
		p.Color2 = pixel.From3(c.Color2)
	}
	if c.Has(protocol.FReverse) {
		p.Reverse = c.Reverse
	}
	if c.Has(protocol.FDensity) {
		p.Density = c.Density
	}
	if c.Has(protocol.FLevel) {
		p.Level = c.Level
	}
}

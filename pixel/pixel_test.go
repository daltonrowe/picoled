package pixel

import (
	"image/color"
	"testing"
)

func TestClamp8(t *testing.T) {
	cases := map[float64]uint8{-100: 0, -0.4: 0, 0: 0, 127.4: 127, 127.6: 128, 255: 255, 300: 255}
	for in, want := range cases {
		if got := Clamp8(in); got != want {
			t.Errorf("Clamp8(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestGammaTableMonotonicAndEndpoints(t *testing.T) {
	if gammaLUT[0] != 0 || gammaLUT[255] != 255 {
		t.Fatalf("endpoints %d %d", gammaLUT[0], gammaLUT[255])
	}
	for i := 1; i < 256; i++ {
		if gammaLUT[i] < gammaLUT[i-1] {
			t.Fatalf("not monotonic at %d", i)
		}
	}
	if gammaLUT[128] >= 64 {
		t.Errorf("gamma should darken midtones, got %d", gammaLUT[128])
	}
}

func TestHSV(t *testing.T) {
	cases := []struct {
		h, s, v float64
		want    color.RGBA
	}{
		{0, 1, 1, RGB(255, 0, 0)},
		{1.0 / 3, 1, 1, RGB(0, 255, 0)},
		{2.0 / 3, 1, 1, RGB(0, 0, 255)},
		{1, 1, 1, RGB(255, 0, 0)},
		{0.5, 0, 1, RGB(255, 255, 255)},
		{0.2, 1, 0, RGB(0, 0, 0)},
	}
	for _, c := range cases {
		if got := HSV(c.h, c.s, c.v); got != c.want {
			t.Errorf("HSV(%v,%v,%v) = %v want %v", c.h, c.s, c.v, got, c.want)
		}
	}
}

func TestLerp(t *testing.T) {
	a, b := RGB(0, 100, 200), RGB(200, 100, 0)
	if got := Lerp(a, b, 0); got != a {
		t.Errorf("t=0 %v", got)
	}
	if got := Lerp(a, b, 1); got != b {
		t.Errorf("t=1 %v", got)
	}
	if got := Lerp(a, b, 0.5); got != RGB(100, 100, 100) {
		t.Errorf("t=.5 %v", got)
	}
	if got := Lerp(a, b, 7); got != b {
		t.Errorf("clamped %v", got)
	}
}

func TestPostProcess(t *testing.T) {
	src := []color.RGBA{RGB(255, 128, 0), RGB(10, 10, 10)}
	dst := make([]color.RGBA, 2)
	PostProcess(dst, src, 255, false)
	if dst[0] != src[0] || dst[1] != src[1] {
		t.Errorf("identity failed: %v", dst)
	}
	PostProcess(dst, src, 128, false)
	if dst[0] != RGB(128, 64, 0) {
		t.Errorf("half brightness: %v", dst[0])
	}
	PostProcess(dst, src, 255, true)
	if dst[0].R != 255 || dst[0].G >= 128 || dst[0].B != 0 {
		t.Errorf("gamma: %v", dst[0])
	}
	// in place
	PostProcess(src, src, 0, false)
	if src[0] != RGB(0, 0, 0) {
		t.Errorf("zero brightness: %v", src[0])
	}
}

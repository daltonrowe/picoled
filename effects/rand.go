package effects

// rng is a tiny xorshift32 generator. Effects want cheap, deterministic
// randomness, not math/rand's footprint.
type rng uint32

func newRng(seed uint32) rng {
	if seed == 0 {
		seed = 0x9e3779b9
	}
	return rng(seed)
}

func (r *rng) next() uint32 {
	x := uint32(*r)
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	*r = rng(x)
	return x
}

// float returns a value in [0,1).
func (r *rng) float() float64 {
	return float64(r.next()>>8) / float64(1<<24)
}

// intn returns a value in [0,n).
func (r *rng) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() % uint32(n))
}

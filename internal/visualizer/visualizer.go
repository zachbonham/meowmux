// Package visualizer turns audio samples into bar levels.
package visualizer

import (
	"math"
	"math/bits"
	"math/cmplx"
	"time"
)

// WindowSize is how many samples each analysis uses: about 46 ms at 44.1 kHz,
// which is short enough to follow drums and long enough to separate bass notes.
const WindowSize = 2048

const (
	minFreq = 50.0
	maxFreq = 14000.0

	// Levels from floorDB to ceilDB fill the bar. Music loses energy as pitch
	// rises, so tiltDB per octave from 1 kHz keeps the right-hand bars moving.
	floorDB = -62.0
	ceilDB  = -14.0
	tiltDB  = 3.0

	riseTime = 25 * time.Millisecond
	fallTime = 180 * time.Millisecond
)

// Analyzer holds the smoothed level of each bar. It is not safe for
// concurrent use.
type Analyzer struct {
	rate   float64
	window [WindowSize]float64
	fft    [WindowSize]complex128
	mags   [WindowSize / 2]float64
	levels []float64
}

func New(sampleRate int) *Analyzer {
	a := &Analyzer{rate: float64(sampleRate)}
	for i := range a.window { // Hann
		a.window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/WindowSize)
	}
	return a
}

// Update analyzes WindowSize samples and returns the given number of levels
// from 0 to 1, low pitches first. elapsed is the time since the last call.
// The result is only valid until the next call.
func (a *Analyzer) Update(samples []float64, bars int, elapsed time.Duration) []float64 {
	if len(a.levels) != bars {
		a.levels = make([]float64, bars)
	}
	if bars == 0 {
		return nil
	}
	for i := range a.fft {
		a.fft[i] = complex(samples[i]*a.window[i], 0)
	}
	transform(a.fft[:])
	for i := range a.mags {
		// The scale makes a full-volume sine wave measure 1.
		a.mags[i] = cmplx.Abs(a.fft[i]) * 4 / WindowSize
	}

	top := min(maxFreq, a.rate/2*0.95)
	step := math.Pow(top/minFreq, 1/float64(bars))
	low := minFreq
	for i := range a.levels {
		high := low * step
		target := level(a.peak(low, high), math.Sqrt(low*high))
		smoothing := riseTime
		if target < a.levels[i] {
			smoothing = fallTime
		}
		a.levels[i] += (target - a.levels[i]) * (1 - math.Exp(-elapsed.Seconds()/smoothing.Seconds()))
		low = high
	}
	return a.levels
}

// peak returns the strongest magnitude between two frequencies.
func (a *Analyzer) peak(low, high float64) float64 {
	binWidth := a.rate / WindowSize
	lo, hi := low/binWidth, high/binWidth
	// Bass bars are narrower than one bin, so interpolate at the edges.
	best := max(a.at(lo), a.at(hi))
	for i := int(math.Ceil(lo)); i <= int(hi); i++ {
		best = max(best, a.at(float64(i)))
	}
	return best
}

func (a *Analyzer) at(bin float64) float64 {
	i := int(bin)
	if i+1 >= len(a.mags) {
		return a.mags[len(a.mags)-1]
	}
	frac := bin - float64(i)
	return a.mags[i]*(1-frac) + a.mags[i+1]*frac
}

func level(mag, freq float64) float64 {
	if mag <= 0 {
		return 0
	}
	db := 20*math.Log10(mag) + tiltDB*math.Log2(freq/1000)
	return min(max((db-floorDB)/(ceilDB-floorDB), 0), 1)
}

// transform is an in-place radix-2 FFT. len(x) must be a power of two.
func transform(x []complex128) {
	n := len(x)
	shift := 64 - bits.TrailingZeros(uint(n))
	for i := range x {
		if j := int(bits.Reverse64(uint64(i)) >> shift); i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		root := cmplx.Rect(1, -2*math.Pi/float64(size))
		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := start; k < start+size/2; k++ {
				even, odd := x[k], x[k+size/2]*w
				x[k], x[k+size/2] = even+odd, even-odd
				w *= root
			}
		}
	}
}

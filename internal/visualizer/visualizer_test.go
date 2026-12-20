package visualizer

import (
	"math"
	"testing"
	"time"
)

const (
	rate  = 44100
	bars  = 24
	frame = 33 * time.Millisecond
)

func tone(freq, amp float64) []float64 {
	s := make([]float64, WindowSize)
	for i := range s {
		s[i] = amp * math.Sin(2*math.Pi*freq*float64(i)/rate)
	}
	return s
}

// barFor returns the bar that covers a frequency.
func barFor(freq float64) int {
	return int(math.Log(freq/minFreq) / math.Log(maxFreq/minFreq) * bars)
}

func settle(a *Analyzer, samples []float64) []float64 {
	var levels []float64
	for range 60 {
		levels = a.Update(samples, bars, frame)
	}
	return levels
}

func TestToneLightsItsOwnBar(t *testing.T) {
	for _, freq := range []float64{80, 220, 440, 1000, 5000, 12000} {
		levels := settle(New(rate), tone(freq, 0.1))
		best := 0
		for i, l := range levels {
			if l > levels[best] {
				best = i
			}
		}
		if want := barFor(freq); best < want-1 || best > want+1 {
			t.Errorf("%v Hz peaked at bar %d, want about %d", freq, best, want)
		}
	}
}

func TestMagnitudeScale(t *testing.T) {
	a := New(rate)
	freq := 100 * float64(rate) / WindowSize // exactly on a bin
	a.Update(tone(freq, 1), bars, frame)
	if got := a.mags[100]; math.Abs(got-1) > 0.01 {
		t.Errorf("full-volume sine measured %v, want 1", got)
	}
}

func TestLouderIsTaller(t *testing.T) {
	bar := barFor(1000)
	quiet := settle(New(rate), tone(1000, 0.01))[bar]
	loud := settle(New(rate), tone(1000, 0.1))[bar]
	if quiet <= 0 || loud <= quiet {
		t.Errorf("quiet = %v, loud = %v", quiet, loud)
	}
}

func TestSilence(t *testing.T) {
	for i, l := range New(rate).Update(make([]float64, WindowSize), bars, frame) {
		if l != 0 {
			t.Errorf("bar %d = %v, want 0", i, l)
		}
	}
}

func TestBarsFallGradually(t *testing.T) {
	a, bar := New(rate), barFor(1000)
	before := settle(a, tone(1000, 0.1))[bar]
	silence := make([]float64, WindowSize)
	after := a.Update(silence, bars, frame)[bar]
	if after >= before || after < before/2 {
		t.Errorf("one frame of silence took %v to %v", before, after)
	}
	if end := settle(a, silence)[bar]; end > 0.01 {
		t.Errorf("bar stuck at %v", end)
	}
}

func TestLowSampleRateAndBarCounts(t *testing.T) {
	for _, r := range []int{8000, 22050, 48000} {
		a := New(r)
		for _, n := range []int{0, 1, 7, 100} {
			if got := len(a.Update(tone(440, 1), n, frame)); got != n {
				t.Errorf("rate %d: got %d bars, want %d", r, got, n)
			}
		}
	}
}

func BenchmarkUpdate(b *testing.B) {
	a, s := New(rate), tone(440, 0.5)
	for b.Loop() {
		a.Update(s, bars, frame)
	}
}

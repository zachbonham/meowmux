package player

import (
	"testing"
	"time"
)

func TestTapFollowsWhatIsHeard(t *testing.T) {
	tp := &tap{rate: 1000} // 1 sample per ms, so latency is 100 samples
	samples := make([][2]float64, 300)
	for i := range samples {
		samples[i] = [2]float64{float64(i), float64(i)}
	}
	start := time.Now()
	tp.write(samples, start)

	dst := make([]float64, 10)
	for _, tt := range []struct {
		after time.Duration
		want  float64 // newest sample returned
	}{{0, 199}, {40 * time.Millisecond, 239}, {time.Second, 299}} {
		tp.read(dst, start.Add(tt.after))
		if dst[9] != tt.want || dst[0] != tt.want-9 {
			t.Errorf("after %v got %v..%v, want to end at %v", tt.after, dst[0], dst[9], tt.want)
		}
	}
}

func TestTapBeforeAndAfterWrapping(t *testing.T) {
	tp := &tap{rate: 44100}
	dst := []float64{1, 1, 1}
	tp.read(dst, time.Now())
	if dst[0] != 0 || dst[2] != 0 {
		t.Errorf("empty tap returned %v, want silence", dst)
	}

	start := time.Now()
	chunk := make([][2]float64, 1000)
	n := 0
	for range 40 {
		for i := range chunk {
			chunk[i] = [2]float64{float64(n), float64(n)}
			n++
		}
		tp.write(chunk, start)
	}
	tp.read(dst, start.Add(time.Second))
	if dst[2] != float64(n-1) {
		t.Errorf("after wrapping got %v, want %v", dst[2], n-1)
	}
}

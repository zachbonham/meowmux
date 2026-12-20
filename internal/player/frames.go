package player

// frameIndex finds where each MP3 frame starts, so that playback can jump to
// a time while the rest of the track is still downloading.
type frameIndex struct {
	starts  []int
	samples int  // per frame
	next    int  // where scanning resumes
	tagDone bool // the ID3v2 tag at the start, if any, has been skipped
}

// Layer III bitrates in kbps, for MPEG-1 and MPEG-2.
var bitrates = [2][15]int{
	{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320},
	{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
}

var sampleRates = [3]int{44100, 48000, 32000}

// parseFrame reads a 4-byte MPEG-1 or MPEG-2 Layer III header. It returns the
// frame's size in bytes and samples, or ok = false if it is not a header.
func parseFrame(h []byte) (size, samples int, ok bool) {
	if h[0] != 0xFF || h[1]&0xE0 != 0xE0 || h[1]>>1&3 != 1 {
		return 0, 0, false
	}
	var low int // 1 for MPEG-2, which halves the sample rate and frame length
	switch h[1] >> 3 & 3 {
	case 3:
	case 2:
		low = 1
	default:
		return 0, 0, false
	}
	bitrate, rate := int(h[2]>>4), int(h[2]>>2&3)
	if bitrate == 0 || bitrate == 15 || rate == 3 {
		return 0, 0, false
	}
	samples = 1152 >> low
	size = samples/8*bitrates[low][bitrate]*1000/(sampleRates[rate]>>low) + int(h[2]>>1&1)
	return size, samples, true
}

// update indexes the frames that have arrived in full since the last call.
func (x *frameIndex) update(data []byte) {
	if !x.tagDone {
		if len(data) < 10 {
			return
		}
		if string(data[:3]) == "ID3" {
			x.next = 10 + int(data[6])<<21 + int(data[7])<<14 + int(data[8])<<7 + int(data[9])
		}
		x.tagDone = true
	}
	for x.next+4 <= len(data) {
		size, samples, ok := parseFrame(data[x.next : x.next+4])
		if !ok {
			x.next++
			continue
		}
		if x.next+size > len(data) {
			return
		}
		x.starts = append(x.starts, x.next)
		x.samples = samples
		x.next += size
	}
}

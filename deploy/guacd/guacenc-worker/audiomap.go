package main

import (
	"bufio"
	"cmp"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"math/cmplx"
	"slices"
)

// An audio map: what the web app's recording player shows of a media
// stream's recording, the whole of it at once, so an operator finds its
// busy stretches and goes from one to the next (docs: media_stream, The
// recording). Made from its sound decoded to mapRate mono, read once:
//
//   - peaks: each mapPeakMs's lowest and highest sample, as int8;
//   - a coarse spectrogram: mapColsPerS columns a second, mapBands bands
//     log-spaced from mapMinHz to mapMaxHz, each its loudest bin, 1..255
//     from -120 dBFS to 0 (0: nothing), as the Live tab's picture keeps them;
//   - segments: the stretches louder than the recording's noise there (a
//     local floor: the quieter frames around, so a noise that changes does
//     not hide them), pauses under mapMergeMs within one, those under
//     mapMinMs left out; each its start and end (ms), its peak and its
//     level (dBFS), and how much louder than its noise it is (dB).

const (
	mapRate     = 16000
	mapPeakMs   = 20
	mapColsPerS = 4
	mapBands    = 48
	mapMinHz    = 80
	mapMaxHz    = 8000
	mapFFT      = 2048
	mapStoreDB  = -120.0

	// A frame (mapPeakMs) is loud when its level is mapOverNoiseDB over the
	// noise around it (its floor: the mapFloorShare quietest of the frames
	// within mapFloorWindowS either side), and at least mapQuietDB; it stays
	// so down to mapHoldDB under that.
	mapOverNoiseDB  = 10.0
	mapHoldDB       = 4.0
	mapQuietDB      = -70.0
	mapFloorShare   = 0.15
	mapFloorWindowS = 15
	mapMergeMs      = 1000
	mapMinMs        = 300
	mapPadMs        = 150
	// mapMaxSegments bounds the segments a map lists: the loudest over their noise kept.
	mapMaxSegments = 5000
)

// audioMap is the map as JSON.
type audioMap struct {
	Version     int          `json:"version"`
	DurationMs  int64        `json:"duration_ms"`
	Peaks       mapPeaks     `json:"peaks"`
	Spectrogram mapSpectrum  `json:"spectrogram"`
	NoiseDB     float64      `json:"noise_db"`
	Segments    [][5]float64 `json:"segments"`
	// Cut: there were more segments than mapMaxSegments (the loudest over their noise kept).
	Cut bool `json:"cut,omitempty"`
}

type mapPeaks struct {
	PerS int `json:"per_s"`
	// Data: a min, max pair (int8, of 127) a peak, base64.
	Data string `json:"data"`
}

type mapSpectrum struct {
	ColsPerS int     `json:"cols_per_s"`
	Bands    int     `json:"bands"`
	MinHz    int     `json:"min_hz"`
	MaxHz    int     `json:"max_hz"`
	StoreDB  float64 `json:"store_db"`
	// Data: the columns in turn, each its bands lowest first, base64.
	Data string `json:"data"`
}

// buildAudioMap reads s16le mono samples at mapRate from r.
func buildAudioMap(r io.Reader) (*audioMap, error) {
	br := bufio.NewReaderSize(r, 64<<10)
	perPeak := mapRate * mapPeakMs / 1000
	hop := mapRate / mapColsPerS
	window := hann(mapFFT)
	bands := bandBins()
	ring := make([]float64, mapFFT)
	var (
		peaks  []byte
		levels []float64
		maxes  []float64
		spec   []byte
		total  int64
		lo, hi float64 = 1, -1
		sq     float64
		n      int
		sinceH int
		at     int
	)
	buf := make([]byte, 2)
	for {
		if _, err := io.ReadFull(br, buf); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return nil, err
		}
		v := float64(int16(binary.LittleEndian.Uint16(buf))) / 32768
		total++
		lo, hi = min(lo, v), max(hi, v)
		sq += v * v
		n++
		if n == perPeak {
			peaks = append(peaks, byte(int8(math.Round(lo*127))), byte(int8(math.Round(hi*127))))
			levels = append(levels, dbOf(math.Sqrt(sq/float64(n))))
			maxes = append(maxes, max(-lo, hi))
			lo, hi, sq, n = 1, -1, 0, 0
		}
		ring[at] = v
		at = (at + 1) % mapFFT
		if sinceH++; sinceH == hop {
			sinceH = 0
			spec = append(spec, column(ring, at, window, bands)...)
		}
	}
	if n > 0 {
		peaks = append(peaks, byte(int8(math.Round(lo*127))), byte(int8(math.Round(hi*127))))
		levels = append(levels, dbOf(math.Sqrt(sq/float64(n))))
		maxes = append(maxes, max(-lo, hi))
	}
	segs, noise, cut := segments(levels, maxes)
	return &audioMap{
		Version:    1,
		DurationMs: total * 1000 / mapRate,
		Peaks:      mapPeaks{PerS: 1000 / mapPeakMs, Data: base64.StdEncoding.EncodeToString(peaks)},
		Spectrogram: mapSpectrum{ColsPerS: mapColsPerS, Bands: mapBands, MinHz: mapMinHz, MaxHz: mapMaxHz, StoreDB: mapStoreDB,
			Data: base64.StdEncoding.EncodeToString(spec)},
		NoiseDB:  round1(noise),
		Segments: segs,
		Cut:      cut,
	}, nil
}

// dbOf is an amplitude in dBFS, mapStoreDB at most below.
func dbOf(v float64) float64 {
	if v <= 0 {
		return mapStoreDB
	}
	return max(mapStoreDB, 20*math.Log10(v))
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func hann(n int) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
	}
	return w
}

// bandBins are each band's first and last FFT bin.
func bandBins() [][2]int {
	binHz := float64(mapRate) / mapFFT
	out := make([][2]int, mapBands)
	for b := range out {
		lo := mapMinHz * math.Pow(float64(mapMaxHz)/mapMinHz, float64(b)/mapBands)
		hi := mapMinHz * math.Pow(float64(mapMaxHz)/mapMinHz, float64(b+1)/mapBands)
		first := min(mapFFT/2, max(1, int(math.Round(lo/binHz))))
		out[b] = [2]int{first, min(mapFFT/2, max(first, int(math.Round(hi/binHz))-1))}
	}
	return out
}

// column is a spectrogram column of the last mapFFT samples (ring, its
// oldest at at).
func column(ring []float64, at int, window []float64, bands [][2]int) []byte {
	x := make([]complex128, mapFFT)
	for i := range x {
		x[i] = complex(ring[(at+i)%mapFFT]*window[i], 0)
	}
	fft(x)
	ref := float64(mapFFT/4) * float64(mapFFT/4)
	out := make([]byte, mapBands)
	for b, bins := range bands {
		p := 0.0
		for k := bins[0]; k <= bins[1]; k++ {
			p = max(p, math.Pow(cmplx.Abs(x[k]), 2))
		}
		if p <= 0 {
			continue
		}
		db := 10 * math.Log10(p/ref)
		if db > mapStoreDB {
			out[b] = byte(max(1, min(255, math.Round((1-db/mapStoreDB)*255))))
		}
	}
	return out
}

// fft transforms x in place (its length a power of two).
func fft(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		w := cmplx.Exp(complex(0, -2*math.Pi/float64(size)))
		for start := 0; start < n; start += size {
			wk := complex(1, 0)
			for k := 0; k < size/2; k++ {
				a, b := x[start+k], x[start+k+size/2]*wk
				x[start+k], x[start+k+size/2] = a+b, a-b
				wk *= w
			}
		}
	}
}

// segments are the loud stretches of levels (a frame's RMS each mapPeakMs,
// dBFS; maxes its peak amplitude): [start ms, end ms, peak dBFS, level
// dBFS, over its noise dB (its level over the mean of its frames' floors)],
// in time; the recording's noise (the median of the local floors); and
// whether more were found than mapMaxSegments.
func segments(levels, maxes []float64) ([][5]float64, float64, bool) {
	if len(levels) == 0 {
		return [][5]float64{}, mapStoreDB, false
	}
	floors := localFloors(levels)
	type span struct{ from, to int }
	var spans []span
	loud := false
	for i, l := range levels {
		on := max(floors[i]+mapOverNoiseDB, mapQuietDB)
		switch {
		case !loud && l > on:
			loud = true
			spans = append(spans, span{i, i + 1})
		case loud && l > on-mapHoldDB:
			spans[len(spans)-1].to = i + 1
		default:
			loud = false
		}
	}
	// Pauses under mapMergeMs within one; under mapMinMs left out.
	merge := mapMergeMs / mapPeakMs
	var joined []span
	for _, s := range spans {
		if len(joined) > 0 && s.from-joined[len(joined)-1].to < merge {
			joined[len(joined)-1].to = s.to
			continue
		}
		joined = append(joined, s)
	}
	pad := mapPadMs / mapPeakMs
	var out [][5]float64
	for _, s := range joined {
		if (s.to-s.from)*mapPeakMs < mapMinMs {
			continue
		}
		peak, sum, floor := 0.0, 0.0, 0.0
		for i := s.from; i < s.to; i++ {
			peak = max(peak, maxes[i])
			sum += math.Pow(10, levels[i]/10)
			floor += floors[i]
		}
		n := float64(s.to - s.from)
		level := 10 * math.Log10(sum/n)
		from := max(0, s.from-pad)
		to := min(len(levels), s.to+pad)
		out = append(out, [5]float64{float64(from * mapPeakMs), float64(to * mapPeakMs), round1(dbOf(peak)), round1(level),
			round1(level - floor/n)})
	}
	cut := false
	if len(out) > mapMaxSegments {
		// The loudest kept, in time.
		slices.SortStableFunc(out, func(a, b [5]float64) int { return cmp.Compare(b[4], a[4]) })
		out = out[:mapMaxSegments]
		slices.SortFunc(out, func(a, b [5]float64) int { return cmp.Compare(a[0], b[0]) })
		cut = true
	}
	sorted := slices.Clone(floors)
	slices.Sort(sorted)
	if out == nil {
		out = [][5]float64{}
	}
	return out, sorted[len(sorted)/2], cut
}

// localFloors are each frame's noise: the mapFloorShare quietest level of
// the frames within mapFloorWindowS either side, worked out a second at a
// time.
func localFloors(levels []float64) []float64 {
	perS := 1000 / mapPeakMs
	reach := mapFloorWindowS * perS
	blocks := (len(levels) + perS - 1) / perS
	byBlock := make([]float64, blocks)
	window := make([]float64, 0, 2*reach+perS)
	for b := range byBlock {
		from := max(0, b*perS-reach)
		to := min(len(levels), b*perS+perS+reach)
		window = append(window[:0], levels[from:to]...)
		slices.Sort(window)
		byBlock[b] = window[int(mapFloorShare*float64(len(window)-1))]
	}
	out := make([]float64, len(levels))
	for i := range out {
		out[i] = byBlock[i/perS]
	}
	return out
}

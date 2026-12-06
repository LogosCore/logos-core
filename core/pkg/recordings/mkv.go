package recordings

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"math"

	"github.com/logoscore/logos-golang-protocol/protocol"
)

// A media stream's recording as Matroska (docs: Task Results and Actions,
// media_stream): its frames, as core recorded them (frameLog), muxed into
// one file ffmpeg reads, each track by its codec, every frame at its time.
// The segment and each cluster say no size (as a live Matroska does), so
// it is written as it is read, never held whole.

// Element ids.
const (
	ebmlHeader         = 0x1A45DFA3
	ebmlVersion        = 0x4286
	ebmlReadVersion    = 0x42F7
	ebmlMaxIDLength    = 0x42F2
	ebmlMaxSizeLength  = 0x42F3
	ebmlDocType        = 0x4282
	ebmlDocTypeVersion = 0x4287
	ebmlDocTypeRead    = 0x4285
	mkvSegment         = 0x18538067
	mkvInfo            = 0x1549A966
	mkvTimestampScale  = 0x2AD7B1
	mkvMuxingApp       = 0x4D80
	mkvWritingApp      = 0x5741
	mkvTracks          = 0x1654AE6B
	mkvTrackEntry      = 0xAE
	mkvTrackNumber     = 0xD7
	mkvTrackUID        = 0x73C5
	mkvTrackType       = 0x83
	mkvFlagLacing      = 0x9C
	mkvName            = 0x536E
	mkvCodecID         = 0x86
	mkvCodecPrivate    = 0x63A2
	mkvVideo           = 0xE0
	mkvPixelWidth      = 0xB0
	mkvPixelHeight     = 0xBA
	mkvAudio           = 0xE1
	mkvSampling        = 0xB5
	mkvChannels        = 0x9F
	mkvBitDepth        = 0x6264
	mkvCluster         = 0x1F43B675
	mkvTimestamp       = 0xE7
	mkvSimpleBlock     = 0xA3
)

// mkvUnknownSize is an element's size when it does not say one.
var mkvUnknownSize = []byte{0x01, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}

// clusterSpan is how long a cluster runs at most, in milliseconds: well
// within a block's 16-bit time from its cluster's.
const clusterSpan = 5000

// mkvCodec is a track's codec as Matroska names it.
func mkvCodec(codec string) string {
	switch codec {
	case protocol.CodecMJPEG:
		return "V_MJPEG"
	case protocol.CodecH264:
		// Its frames in Annex B form, as they came: ffmpeg reads them so.
		return "V_MPEG4/ISO/AVC"
	case protocol.CodecVP8:
		return "V_VP8"
	case protocol.CodecPCMS16LE:
		return "A_PCM/INT/LIT"
	case protocol.CodecOpus:
		return "A_OPUS"
	}
	return ""
}

// opusHead is an Opus track's codec private: its identification header.
func opusHead(channels uint64) []byte {
	b := []byte("OpusHead")
	b = append(b, 1, byte(channels))
	b = binary.LittleEndian.AppendUint16(b, 0)
	b = binary.LittleEndian.AppendUint32(b, 48000)
	b = binary.LittleEndian.AppendUint16(b, 0)
	return append(b, 0)
}

// WriteMatroska writes the frames r reads (a recording's frame log) as
// Matroska: tracks, then the frames, a cluster each clusterSpan or when a
// frame's time leaves its cluster's reach. A frame of a track not among
// tracks is left out. It returns how many frames it wrote.
func WriteMatroska(w io.Writer, tracks []protocol.MediaTrack, r io.Reader) (int, error) {
	bw := bufio.NewWriterSize(w, 256<<10)
	head := element(ebmlHeader, concat(
		uintElement(ebmlVersion, 1), uintElement(ebmlReadVersion, 1), uintElement(ebmlMaxIDLength, 4),
		uintElement(ebmlMaxSizeLength, 8), element(ebmlDocType, []byte("matroska")), uintElement(ebmlDocTypeVersion, 4),
		uintElement(ebmlDocTypeRead, 2)))
	number := map[uint64]byte{}
	var entries [][]byte
	for i, t := range tracks {
		codec := mkvCodec(t.Codec)
		if codec == "" || i >= 126 {
			continue
		}
		n := byte(i + 1)
		number[t.ID] = n
		fields := [][]byte{uintElement(mkvTrackNumber, uint64(n)), uintElement(mkvTrackUID, uint64(n)), uintElement(mkvFlagLacing, 0),
			element(mkvCodecID, []byte(codec))}
		if t.Label != "" {
			fields = append(fields, element(mkvName, []byte(t.Label)))
		}
		if t.Kind == protocol.MediaVideo {
			fields = append(fields, uintElement(mkvTrackType, 1))
			var video [][]byte
			if t.Width > 0 && t.Height > 0 {
				video = append(video, uintElement(mkvPixelWidth, t.Width), uintElement(mkvPixelHeight, t.Height))
			}
			fields = append(fields, element(mkvVideo, concat(video...)))
		} else {
			fields = append(fields, uintElement(mkvTrackType, 2))
			rate, channels := t.Rate, max(t.Channels, 1)
			audio := [][]byte{floatElement(mkvSampling, float64(rate)), uintElement(mkvChannels, channels)}
			switch t.Codec {
			case protocol.CodecPCMS16LE:
				audio = append(audio, uintElement(mkvBitDepth, 16))
			case protocol.CodecOpus:
				audio[0] = floatElement(mkvSampling, 48000)
				fields = append(fields, element(mkvCodecPrivate, opusHead(channels)))
			}
			fields = append(fields, element(mkvAudio, concat(audio...)))
		}
		entries = append(entries, element(mkvTrackEntry, concat(fields...)))
	}
	if len(entries) == 0 {
		return 0, errors.New("the stream has no track to write")
	}
	info := element(mkvInfo, concat(uintElement(mkvTimestampScale, 1_000_000), element(mkvMuxingApp, []byte("logos-core")),
		element(mkvWritingApp, []byte("logos-core"))))
	out := concat(head, id(mkvSegment), mkvUnknownSize, info, element(mkvTracks, concat(entries...)))
	if _, err := bw.Write(out); err != nil {
		return 0, err
	}
	frames := 0
	cluster := int64(-1)
	err := readFrames(r, func(f frame) error {
		n, ok := number[f.track]
		if !ok {
			return nil
		}
		ts := int64(f.ts)
		if cluster < 0 || ts-cluster >= clusterSpan || ts < cluster+math.MinInt16 || ts > cluster+math.MaxInt16 {
			cluster = ts
			if _, err := bw.Write(concat(id(mkvCluster), mkvUnknownSize, uintElement(mkvTimestamp, uint64(ts)))); err != nil {
				return err
			}
		}
		block := make([]byte, 0, 4+len(f.payload))
		block = append(block, 0x80|n)
		block = binary.BigEndian.AppendUint16(block, uint16(int16(ts-cluster)))
		flags := byte(0)
		if f.key {
			flags = 0x80
		}
		block = append(block, flags)
		block = append(block, f.payload...)
		if _, err := bw.Write(element(mkvSimpleBlock, block)); err != nil {
			return err
		}
		frames++
		return nil
	})
	if err != nil {
		return frames, err
	}
	return frames, bw.Flush()
}

// id is an element's id as it is written: its own bytes, its marker kept.
func id(v uint32) []byte {
	switch {
	case v > 0xFFFFFF:
		return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
	case v > 0xFFFF:
		return []byte{byte(v >> 16), byte(v >> 8), byte(v)}
	case v > 0xFF:
		return []byte{byte(v >> 8), byte(v)}
	}
	return []byte{byte(v)}
}

// size is an element's size as a variable-length integer, in the fewest
// bytes that hold it.
func size(n uint64) []byte {
	for l := 1; l <= 8; l++ {
		if n < 1<<(7*l)-1 {
			b := make([]byte, l)
			for i := l - 1; i >= 0; i-- {
				b[i] = byte(n)
				n >>= 8
			}
			b[0] |= 1 << (8 - l)
			return b
		}
	}
	return nil
}

func element(v uint32, body []byte) []byte { return concat(id(v), size(uint64(len(body))), body) }

func uintElement(v uint32, n uint64) []byte {
	b := binary.BigEndian.AppendUint64(nil, n)
	for len(b) > 1 && b[0] == 0 {
		b = b[1:]
	}
	return element(v, b)
}

func floatElement(v uint32, f float64) []byte {
	return element(v, binary.BigEndian.AppendUint64(nil, math.Float64bits(f)))
}

func concat(parts ...[]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// A frame as a media recording keeps it (its frame log): its track, its
// time (ms from the stream's start), whether it is a key frame, and its
// payload, one after another: uvarint track, uvarint ts, a flags byte
// (1: key), uvarint length, the payload.
type frame struct {
	track   uint64
	ts      uint64
	key     bool
	payload []byte
}

func appendFrame(b []byte, f frame) []byte {
	b = binary.AppendUvarint(b, f.track)
	b = binary.AppendUvarint(b, f.ts)
	flags := byte(0)
	if f.key {
		flags = 1
	}
	b = append(b, flags)
	b = binary.AppendUvarint(b, uint64(len(f.payload)))
	return append(b, f.payload...)
}

// readFrames reads a frame log to its end, each frame to fn; a log cut
// inside a frame (a part lost) ends there.
func readFrames(r io.Reader, fn func(frame) error) error {
	br := bufio.NewReaderSize(r, 256<<10)
	for {
		f, ok := nextFrame(br)
		if !ok {
			return nil
		}
		if err := fn(f); err != nil {
			return err
		}
	}
}

// nextFrame reads the log's next frame: false at its end, or where it is
// cut short.
func nextFrame(br *bufio.Reader) (frame, bool) {
	track, err1 := binary.ReadUvarint(br)
	ts, err2 := binary.ReadUvarint(br)
	flags, err3 := br.ReadByte()
	n, err4 := binary.ReadUvarint(br)
	if errors.Join(err1, err2, err3, err4) != nil || n > protocol.MaxMediaPayload {
		return frame{}, false
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(br, payload); err != nil {
		return frame{}, false
	}
	return frame{track: track, ts: ts, key: flags&1 != 0, payload: payload}, true
}

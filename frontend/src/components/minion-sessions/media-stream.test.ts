import { describe, expect, it } from "vitest"
import {
  MAX_AUDIO_AHEAD,
  SoundQueue,
  h264Codec,
  mediaURL,
  nalUnits,
  nextAudioStart,
  pcmChannels,
  readFrame,
  singleTrackHeading,
  trackSpecText,
  trackText,
} from "./media-stream"

describe("media stream", () => {
  it("reads a frame: track, time, key, payload", () => {
    const buf = new ArrayBuffer(16)
    const v = new DataView(buf)
    v.setUint32(0, 7)
    v.setBigUint64(4, 123456n)
    v.setUint8(12, 1)
    new Uint8Array(buf).set([9, 8, 7], 13)
    expect(readFrame(buf)).toEqual({ track: 7, ts: 123456, key: true, payload: new Uint8Array([9, 8, 7]) })
    expect(readFrame(new ArrayBuffer(12))).toBeNull()
  })

  it("names the socket", () => {
    expect(mediaURL("t 1", { protocol: "https:", host: "core:8443" })).toBe("wss://core:8443/api/v1/minion-tasks/t%201/media")
  })

  it("splits an access unit and names its H.264 codec", () => {
    const au = new Uint8Array([0, 0, 0, 1, 0x09, 0xf0, 0, 0, 0, 1, 0x67, 0x42, 0xc0, 0x1e, 0xaa, 0, 0, 1, 0x68, 0xce, 0, 0, 1, 0x65, 1, 2])
    const nals = nalUnits(au)
    expect(nals.map((n) => n[0] & 0x1f)).toEqual([9, 7, 8, 5])
    expect([...nals[1]]).toEqual([0x67, 0x42, 0xc0, 0x1e, 0xaa])
    expect(h264Codec(au)).toBe("avc1.42c01e")
    expect(h264Codec(new Uint8Array([0, 0, 1, 0x41, 1]))).toBeNull()
  })

  it("reads PCM into channels", () => {
    const b = new Uint8Array(8)
    const v = new DataView(b.buffer)
    v.setInt16(0, 16384, true)
    v.setInt16(2, -32768, true)
    v.setInt16(4, 0, true)
    v.setInt16(6, 32767, true)
    const [l, r] = pcmChannels(b, 2)
    expect([...l]).toEqual([0.5, 0])
    expect(r[0]).toBe(-1)
    expect(r[1]).toBeCloseTo(1, 3)
    expect(pcmChannels(b, 1)[0].length).toBe(4)
  })

  it("queues audio after the last piece, or again from now", () => {
    expect(nextAudioStart(10, 10.5)).toBe(10.5)
    expect(nextAudioStart(10, 9)).toBeCloseTo(10.08)
    expect(nextAudioStart(10, 12)).toBeCloseTo(10.08)
  })

  it("says a track", () => {
    expect(trackText({ id: 1, kind: "video", codec: "h264", label: "Screen", width: 1920, height: 1080, fps: 5 })).toBe(
      "Screen · h264 · 1920×1080 5 fps",
    )
    expect(trackText({ id: 2, kind: "audio", codec: "pcm_s16le", rate: 48000, channels: 2 })).toBe("audio · pcm_s16le · 48 kHz stereo")
    expect(trackSpecText({ id: 1, kind: "video", codec: "mjpeg", label: "Desktop", width: 1280, height: 800, fps: 5 })).toBe(
      "mjpeg · 1280×800 5 fps",
    )
  })

  it("formats single-track heading without repeating matching title and label", () => {
    expect(
      singleTrackHeading("Screen", { id: 1, kind: "video", codec: "mjpeg", label: "Desktop", width: 1280, height: 800, fps: 5 }),
    ).toEqual({
      title: "Screen",
      detail: "Desktop · mjpeg · 1280×800 5 fps",
    })
    expect(
      singleTrackHeading("Webcam", { id: 1, kind: "video", codec: "mjpeg", label: "webcam", width: 640, height: 480, fps: 15 }),
    ).toEqual({
      title: "Webcam",
      detail: "mjpeg · 640×480 15 fps",
    })
    expect(singleTrackHeading(undefined, { id: 1, kind: "audio", codec: "opus", label: "USB Mic", rate: 48000, channels: 1 })).toEqual({
      title: "USB Mic",
      detail: "opus · 48 kHz",
    })
    expect(singleTrackHeading(undefined, { id: 1, kind: "audio", codec: "pcm_s16le", rate: 16000, channels: 2 })).toEqual({
      title: "audio",
      detail: "pcm_s16le · 16 kHz stereo",
    })
  })

  it("says which of the stream's time is heard, as its sound was queued", () => {
    const q = new SoundQueue()
    expect(q.heard(10)).toBeNull()
    // Frames of 50 ms from stream ms 1000, queued at context time 10 (they start 0.08 s on).
    const first = q.place(10, 0.05, 1000)
    expect(first).toBeCloseTo(10.08)
    expect(q.place(10.01, 0.05, 1050)).toBeCloseTo(10.13)
    expect(q.heard(10.05)).toBeNull()
    expect(q.heard(10.1)).toBeCloseTo(1020)
    expect(q.heard(10.15)).toBeCloseTo(1070)
    // After the last, where it ended: the picture waits there.
    expect(q.heard(11)).toBeCloseTo(1100)
    // A burst queued too far ahead: what is queued stops, and it starts again from the newest.
    let stopped = 0
    const b = new SoundQueue()
    for (let i = 0; i < 30; i++) b.place(20, 0.05, i * 50, () => stopped++)
    // Past a second queued, it started again: the newest never over a second ahead.
    expect(stopped).toBeGreaterThan(0)
    const at = b.place(20, 0.05, 1500, () => stopped++)
    expect(at).toBeLessThanOrEqual(20 + MAX_AUDIO_AHEAD)
    expect(b.heard(at + 0.01)).toBeCloseTo(1510)
  })

  it("stops what is queued when the sound is turned off", () => {
    let stopped = 0
    const q = new SoundQueue()
    for (let i = 0; i < 5; i++) q.place(30, 0.05, i * 50, () => stopped++)
    q.stop()
    expect(stopped).toBe(5)
    expect(q.heard(30.1)).toBeNull()
  })
})

// A media stream task's frames as its player reads them (docs: Task Results
// and Actions, media_stream): core's socket sends the tracks first, then
// each frame as a binary message (its track, its time, a key flag, the
// payload), stats each second, and how the stream ended.

/** A track of a media stream, as core's socket's head says it. */
export interface MediaTrack {
  id: number
  kind: "audio" | "video"
  codec: string
  label?: string
  width?: number
  height?: number
  fps?: number
  rate?: number
  channels?: number
}

/** The stream's stats, as core's socket sends them each second. */
export interface MediaStats {
  /** The number of the recording it records now (0: none), and how long that one has run (ms). */
  recording?: number
  recordingMs?: number
  frames: number
  bytes: number
  droppedByMinion: number
  droppedByCore: number
  bytesPerSecond: number
  lagMs: number
}

/** A live speech-to-text event pushed by core for an audio track. */
export interface MediaTranscriptEvent {
  track: number
  /** Milliseconds from the stream's start. */
  ts: number
  text?: string
  speech?: boolean
  error?: string
}

/** A frame, as a binary message carries it. */
export interface MediaFrame {
  track: number
  /** Milliseconds from the stream's start. */
  ts: number
  key: boolean
  payload: Uint8Array
}

/** The socket's URL for a task's stream. */
export function mediaURL(taskId: string, loc: Pick<Location, "protocol" | "host"> = window.location): string {
  const proto = loc.protocol === "https:" ? "wss:" : "ws:"
  return `${proto}//${loc.host}/api/v1/minion-tasks/${encodeURIComponent(taskId)}/media`
}

/** A binary message read as a frame: its track (4 bytes), its time (8), a flags byte, the payload; null for one too short. */
export function readFrame(buf: ArrayBuffer): MediaFrame | null {
  if (buf.byteLength < 13) return null
  const v = new DataView(buf)
  return { track: v.getUint32(0), ts: Number(v.getBigUint64(4)), key: (v.getUint8(12) & 1) === 1, payload: new Uint8Array(buf, 13) }
}

/** The NAL units of an Annex B access unit: each one's bytes, its start code left out. */
export function nalUnits(au: Uint8Array): Uint8Array[] {
  const starts: number[] = []
  for (let i = 0; i + 2 < au.length; i++) {
    if (au[i] === 0 && au[i + 1] === 0 && au[i + 2] === 1) {
      starts.push(i + 3)
      i += 2
    }
  }
  return starts.map((s, n) => {
    let end = n + 1 < starts.length ? starts[n + 1] - 3 : au.length
    // A four-byte start code's leading zero belongs to it.
    if (n + 1 < starts.length && end > s && au[end - 1] === 0) end--
    return au.subarray(s, end)
  })
}

/** A WebCodecs codec string for H.264, from the access unit's SPS ("avc1.PPCCLL"); null when it has none. */
export function h264Codec(au: Uint8Array): string | null {
  const sps = nalUnits(au).find((n) => n.length >= 4 && (n[0] & 0x1f) === 7)
  if (!sps) return null
  const hex = (b: number) => b.toString(16).padStart(2, "0")
  return `avc1.${hex(sps[1])}${hex(sps[2])}${hex(sps[3])}`
}

/** 16-bit little-endian interleaved samples as a channel each of floats, -1 to 1. */
export function pcmChannels(payload: Uint8Array, channels: number): Float32Array[] {
  const n = Math.floor(payload.byteLength / 2 / channels)
  const v = new DataView(payload.buffer, payload.byteOffset, n * 2 * channels)
  const out = Array.from({ length: channels }, () => new Float32Array(n))
  for (let i = 0; i < n; i++) {
    for (let c = 0; c < channels; c++) out[c][i] = v.getInt16((i * channels + c) * 2, true) / 32768
  }
  return out
}

/** How far ahead of now audio may be queued before the player drops what it holds and starts again at now (seconds). */
export const MAX_AUDIO_AHEAD = 1

/**
 * When to play the next piece of a track's audio: right after the last
 * one queued, or a moment from now when that is past or too far ahead (a
 * burst, after a link that polls), so the sound never lags behind
 * the picture for long.
 */
export function nextAudioStart(now: number, queuedUntil: number, lead = 0.08): number {
  if (queuedUntil < now + 0.01 || queuedUntil > now + MAX_AUDIO_AHEAD) return now + lead
  return queuedUntil
}

/** A piece of a track's sound as it was queued: when it plays and ends (the audio context's seconds), its stream ms. */
interface Queued {
  at: number
  end: number
  ts: number
  stop?: () => void
}

/**
 * A track's sound as it is queued to play (nextAudioStart), kept to say
 * which of the stream's time is heard at a moment: what the picture shows
 * as now while the sound is on. When what is queued is too far ahead (a
 * burst), it is stopped, and the sound starts again from the newest.
 */
export class SoundQueue {
  private items: Queued[] = []

  /** When a piece of dur seconds at the stream's ts ms plays, its context's time now being now; stop, to cut it short. */
  place(now: number, dur: number, ts: number, stop?: () => void): number {
    const last = this.items.at(-1)
    const queuedUntil = last ? last.end : 0
    if (queuedUntil > now + MAX_AUDIO_AHEAD) this.stop()
    const at = nextAudioStart(now, this.items.length ? queuedUntil : 0)
    this.items.push({ at, end: at + dur, ts, stop })
    // What ended over two seconds ago is no longer asked for.
    while (this.items.length > 1 && this.items[0].end < now - 2) this.items.shift()
    return at
  }

  /** The stream's ms heard at t (the context's seconds): within a piece, its time; after the last, where it ended; null before any. */
  heard(t: number): number | null {
    for (let i = this.items.length - 1; i >= 0; i--) {
      const q = this.items[i]
      if (q.at <= t) return q.ts + (Math.min(t, q.end) - q.at) * 1000
    }
    return null
  }

  /** Stops what is queued and not yet over (the sound turned off, the track folded, the view closed). */
  stop() {
    for (const q of this.items) q.stop?.()
    this.items = []
  }
}

/** A track's technical details without its label: codec, and video size/fps or audio rate/channels. */
export function trackSpecText(t: MediaTrack): string {
  const video = t.width && t.height ? `${t.width}×${t.height}${t.fps ? ` ${t.fps} fps` : ""}` : ""
  const audio = t.rate ? `${t.rate / 1000} kHz${t.channels === 2 ? " stereo" : ""}` : ""
  return [t.codec, t.kind === "video" ? video : audio].filter(Boolean).join(" · ")
}

/** A track as the player's header says it: its label or kind, codec, size or rate. */
export function trackText(t: MediaTrack): string {
  return [t.label || t.kind, trackSpecText(t)].filter(Boolean).join(" · ")
}

/**
 * Heading for a stream with a single track: the stream's title (or the track's
 * label/kind when untitled), and the track's details without repeating the title.
 */
export function singleTrackHeading(title: string | undefined, t: MediaTrack): { title: string; detail: string } {
  const main = title?.trim() || t.label?.trim() || t.kind
  const label = t.label?.trim()
  const showLabel = Boolean(label && label.toLowerCase() !== main.toLowerCase())
  return {
    title: main,
    detail: [showLabel ? label : "", trackSpecText(t)].filter(Boolean).join(" · "),
  }
}

/** Whether this browser plays a track's codec: MJPEG and PCM anywhere, the rest through WebCodecs. */
export function canPlay(t: MediaTrack): boolean {
  switch (t.codec) {
    case "mjpeg":
    case "pcm_s16le":
      return true
    case "h264":
    case "vp8":
      return typeof VideoDecoder !== "undefined"
    case "opus":
      return typeof AudioDecoder !== "undefined"
  }
  return false
}

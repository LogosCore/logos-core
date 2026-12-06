// The sound of an MP4 core encoded (docs: media_stream, The recording),
// read by its own index, a stretch at a time: the player's picture of the
// sound decodes the AAC around what plays itself (WebCodecs), so each
// sample is drawn at its time in the file exactly, whatever the browser's
// player buffers. The index comes first in core's files (+faststart): the
// moov box, its sound track's sample table (each AAC frame's byte offset,
// size and time) and decoder config, and its edit (the encoder's priming
// samples, which come before 0).

/** An MP4's sound track, as its index says it. */
export interface Mp4Audio {
  /** WebCodecs' name for it: mp4a.40.2 (AAC-LC). */
  codec: string
  /** The AudioSpecificConfig: the decoder's description. */
  description: Uint8Array
  sampleRate: number
  channels: number
  /** Each AAC frame's byte offset in the file, size, and time (s, from the edit's start; the priming's before 0). */
  offsets: number[]
  sizes: number[]
  times: number[]
  /** Each frame's length, s. */
  durations: number[]
}

/** A box: its type, and where its body is in the buffer. */
interface Box {
  type: string
  start: number
  end: number
}

/** The boxes in b from start to end (each box's body). */
function boxes(b: DataView, start: number, end: number): Box[] {
  const out: Box[] = []
  let at = start
  while (at + 8 <= end) {
    let size = b.getUint32(at)
    const type = String.fromCharCode(b.getUint8(at + 4), b.getUint8(at + 5), b.getUint8(at + 6), b.getUint8(at + 7))
    let body = at + 8
    if (size === 1) {
      if (at + 16 > end) break
      size = Number(b.getBigUint64(at + 8))
      body = at + 16
    } else if (size === 0) {
      size = end - at
    }
    if (size < body - at || at + size > end) break
    out.push({ type, start: body, end: at + size })
    at += size
  }
  return out
}

function child(b: DataView, box: Box | undefined, type: string, skip = 0): Box | undefined {
  return box ? boxes(b, box.start + skip, box.end).find((x) => x.type === type) : undefined
}

/** Where the moov box is in a file whose first bytes are head: its offset and size; null when head does not reach it. */
export function findMoov(head: Uint8Array): { offset: number; size: number } | null {
  const b = new DataView(head.buffer, head.byteOffset, head.byteLength)
  let at = 0
  while (at + 8 <= head.byteLength) {
    let size = b.getUint32(at)
    const type = String.fromCharCode(...head.subarray(at + 4, at + 8))
    if (size === 1) {
      if (at + 16 > head.byteLength) return null
      size = Number(b.getBigUint64(at + 8))
    }
    if (type === "moov") return { offset: at, size }
    if (size < 8) return null
    at += size
  }
  return null
}

/** An MPEG-4 descriptor's length (up to 4 bytes of 7 bits). */
function descLength(b: DataView, at: number): [number, number] {
  let n = 0
  for (let i = 0; i < 4; i++) {
    const c = b.getUint8(at + i)
    n = (n << 7) | (c & 0x7f)
    if (!(c & 0x80)) return [n, at + i + 1]
  }
  return [n, at + 4]
}

/** The AudioSpecificConfig in an esds box's body. */
function audioConfig(b: DataView, esds: Box): Uint8Array | null {
  let at = esds.start + 4 // version, flags
  const end = esds.end
  while (at < end) {
    const tag = b.getUint8(at)
    const [len, body] = descLength(b, at + 1)
    if (tag === 0x03) {
      // ES_Descriptor: ES_ID, flags, and what they say is there.
      const flags = b.getUint8(body + 2)
      at = body + 3
      if (flags & 0x80) at += 2
      if (flags & 0x40) at += 1 + b.getUint8(at)
      if (flags & 0x20) at += 2
      continue
    }
    if (tag === 0x04) {
      // DecoderConfigDescriptor: object type, stream type, buffer, bit rates, then its specific info.
      at = body + 13
      continue
    }
    if (tag === 0x05) return new Uint8Array(b.buffer.slice(b.byteOffset + body, b.byteOffset + body + len))
    at = body + len
  }
  return null
}

/** The sound track of an MP4's moov box (the box itself, header first); an error saying what it lacks. */
export function parseMp4Audio(moov: Uint8Array): Mp4Audio {
  const b = new DataView(moov.buffer, moov.byteOffset, moov.byteLength)
  const top = boxes(b, 0, moov.byteLength).find((x) => x.type === "moov")
  if (!top) throw new Error("no moov box")
  const trak = boxes(b, top.start, top.end)
    .filter((x) => x.type === "trak")
    .find((t) => {
      const hdlr = child(b, child(b, t, "mdia"), "hdlr")
      return hdlr && String.fromCharCode(...moov.subarray(hdlr.start + 8, hdlr.start + 12)) === "soun"
    })
  if (!trak) throw new Error("no sound track")
  const mdia = child(b, trak, "mdia")
  const mdhd = child(b, mdia, "mdhd")
  const stbl = child(b, child(b, mdia, "minf"), "stbl")
  if (!mdhd || !stbl) throw new Error("no sample table")
  const timescale = b.getUint8(mdhd.start) === 1 ? b.getUint32(mdhd.start + 20) : b.getUint32(mdhd.start + 12)

  // The edit: where the track's time 0 is in its media (the encoder's priming before it).
  let mediaTime = 0
  const elst = child(b, child(b, trak, "edts"), "elst")
  if (elst) {
    const v1 = b.getUint8(elst.start) === 1
    const count = b.getUint32(elst.start + 4)
    for (let i = 0, at = elst.start + 8; i < count; i++, at += v1 ? 20 : 12) {
      const t = v1 ? Number(b.getBigInt64(at + 8)) : b.getInt32(at + 4)
      if (t >= 0) {
        mediaTime = t
        break
      }
    }
  }

  // The sample entry: mp4a, its channels and rate, its esds.
  const stsd = child(b, stbl, "stsd")
  const mp4a = stsd ? boxes(b, stsd.start + 8, stsd.end).find((x) => x.type === "mp4a") : undefined
  if (!mp4a) throw new Error("its sound is not AAC (no mp4a)")
  const version = b.getUint16(mp4a.start + 8)
  const channels = b.getUint16(mp4a.start + 16)
  const sampleRate = b.getUint32(mp4a.start + 24) >>> 16
  const esds = boxes(b, mp4a.start + 28 + (version === 1 ? 16 : version === 2 ? 36 : 0), mp4a.end).find((x) => x.type === "esds")
  const description = esds ? audioConfig(b, esds) : null
  if (!description || description.length < 2) throw new Error("no AAC config")
  let objectType = description[0] >> 3
  if (objectType === 31) objectType = 32 + (((description[0] & 7) << 3) | (description[1] >> 5))

  // The sample table: sizes, chunks' offsets, frames per chunk, times.
  const stsz = child(b, stbl, "stsz")
  const stco = child(b, stbl, "stco")
  const co64 = child(b, stbl, "co64")
  const stsc = child(b, stbl, "stsc")
  const stts = child(b, stbl, "stts")
  if (!stsz || !(stco || co64) || !stsc || !stts) throw new Error("an incomplete sample table")
  const fixed = b.getUint32(stsz.start + 4)
  const count = b.getUint32(stsz.start + 8)
  const sizes = Array.from({ length: count }, (_, i) => (fixed ? fixed : b.getUint32(stsz.start + 12 + i * 4)))
  const chunkBox = (co64 ?? stco)!
  const chunks = b.getUint32(chunkBox.start + 4)
  const chunkOffset = (c: number) =>
    co64 ? Number(b.getBigUint64(chunkBox.start + 8 + c * 8)) : b.getUint32(chunkBox.start + 8 + c * 4)
  const runs = b.getUint32(stsc.start + 4)
  const offsets: number[] = []
  for (let r = 0, sample = 0; r < runs && sample < count; r++) {
    const first = b.getUint32(stsc.start + 8 + r * 12) - 1
    const per = b.getUint32(stsc.start + 12 + r * 12)
    const last = r + 1 < runs ? b.getUint32(stsc.start + 8 + (r + 1) * 12) - 1 : chunks
    for (let c = first; c < last && sample < count; c++) {
      let at = chunkOffset(c)
      for (let k = 0; k < per && sample < count; k++, sample++) {
        offsets.push(at)
        at += sizes[sample]
      }
    }
  }
  const times: number[] = []
  const durations: number[] = []
  const entries = b.getUint32(stts.start + 4)
  for (let e = 0, dts = 0; e < entries && times.length < count; e++) {
    const n = b.getUint32(stts.start + 8 + e * 8)
    const delta = b.getUint32(stts.start + 12 + e * 8)
    for (let k = 0; k < n && times.length < count; k++, dts += delta) {
      times.push((dts - mediaTime) / timescale)
      durations.push(delta / timescale)
    }
  }
  if (offsets.length !== count || times.length !== count) throw new Error("a sample table that does not add up")
  return { codec: `mp4a.40.${objectType}`, description, sampleRate, channels, offsets, sizes, times, durations }
}

/** The first frame whose sound reaches past t (s): binary search on the frames' times. */
export function frameAt(a: Pick<Mp4Audio, "times" | "durations">, t: number): number {
  let lo = 0
  let hi = a.times.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (a.times[mid] + a.durations[mid] <= t) lo = mid + 1
    else hi = mid
  }
  return lo
}

/** Bytes start..end (inclusive) of url. */
async function range(url: string, start: number, end: number, signal?: AbortSignal): Promise<Uint8Array> {
  const res = await fetch(url, { credentials: "same-origin", headers: { Range: `bytes=${start}-${end}` }, signal })
  if (!res.ok) throw new Error(`core answered ${res.status}`)
  const buf = new Uint8Array(await res.arrayBuffer())
  // A server that ignores ranges sends it all.
  return res.status === 206 ? buf : buf.subarray(start, end + 1)
}

/** An MP4's sound track, read from url by its index (fetched from the file's start). */
export async function loadMp4Audio(url: string, signal?: AbortSignal): Promise<Mp4Audio> {
  const head = await range(url, 0, 64 * 1024 - 1, signal)
  const at = findMoov(head)
  if (!at) throw new Error("its index is not at its start")
  const moov = at.offset + at.size <= head.byteLength ? head.subarray(at.offset, at.offset + at.size) : await range(url, at.offset, at.offset + at.size - 1, signal)
  return parseMp4Audio(moov)
}

/** Frames before a stretch the decoder takes and throws away: AAC's overlap needs the frame before. */
const PREROLL = 2

/**
 * Decodes stretches of an MP4's sound (WebCodecs' AudioDecoder), each from
 * its first frame's time: what it decodes goes to onData in order, a
 * channel each, at its time in the file (ms), and the time it covers.
 */
export class Mp4AudioReader {
  private decoder: AudioDecoder | null = null
  private keepFrom = 0
  private readonly url: string
  private readonly audio: Mp4Audio
  private readonly onData: (channels: Float32Array[], ms: number, spanMs: number) => void

  constructor(url: string, audio: Mp4Audio, onData: (channels: Float32Array[], ms: number, spanMs: number) => void) {
    this.url = url
    this.audio = audio
    this.onData = onData
  }

  /** Whether this browser decodes it. */
  static async supported(a: Mp4Audio): Promise<boolean> {
    if (typeof AudioDecoder === "undefined") return false
    try {
      const r = await AudioDecoder.isConfigSupported({ codec: a.codec, sampleRate: a.sampleRate, numberOfChannels: a.channels, description: a.description })
      return r.supported === true
    } catch {
      return false
    }
  }

  private ensure(): AudioDecoder {
    if (!this.decoder || this.decoder.state === "closed") {
      this.decoder = new AudioDecoder({
        output: (d) => {
          const ms = d.timestamp / 1000
          if (ms >= this.keepFrom - 0.5) {
            const channels = Array.from({ length: d.numberOfChannels }, (_, c) => {
              const a = new Float32Array(d.numberOfFrames)
              d.copyTo(a, { planeIndex: c, format: "f32-planar" })
              return a
            })
            this.onData(channels, ms, (d.numberOfFrames * 1000) / d.sampleRate)
          }
          d.close()
        },
        error: () => {},
      })
    }
    if (this.decoder.state === "unconfigured") {
      const a = this.audio
      this.decoder.configure({ codec: a.codec, sampleRate: a.sampleRate, numberOfChannels: a.channels, description: a.description })
    }
    return this.decoder
  }

  /** Decodes frames first..last-1 (their sound to onData), and resolves once all of it went. */
  async decode(first: number, last: number, signal?: AbortSignal): Promise<void> {
    const a = this.audio
    last = Math.min(last, a.offsets.length)
    if (first >= last) return
    const from = Math.max(0, first - PREROLL)
    const start = a.offsets[from]
    const end = a.offsets[last - 1] + a.sizes[last - 1] - 1
    const bytes = await range(this.url, start, end, signal)
    if (signal?.aborted) return
    const dec = this.ensure()
    this.keepFrom = a.times[first] * 1000
    for (let i = from; i < last; i++) {
      const at = a.offsets[i] - start
      dec.decode(
        new EncodedAudioChunk({
          type: "key",
          timestamp: Math.round(a.times[i] * 1e6),
          duration: Math.round(a.durations[i] * 1e6),
          data: bytes.subarray(at, at + a.sizes[i]),
        }),
      )
    }
    await dec.flush()
  }

  close() {
    if (this.decoder && this.decoder.state !== "closed") this.decoder.close()
  }
}

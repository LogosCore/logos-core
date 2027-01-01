import ipaddr from "ipaddr.js"

// Thin, defensive wrappers over ipaddr.js for network topology derivation.
// Every helper returns null/false rather than throwing so malformed legacy rows
// never crash the map.

export function isValidCidr(value: string): boolean {
  try {
    ipaddr.parseCIDR(value.trim())
    return true
  } catch {
    return false
  }
}

export function isValidIp(value: string): boolean {
  try {
    ipaddr.parse(value.trim())
    return true
  } catch {
    return false
  }
}

export function networkKey(cidr: string): string | null {
  try {
    const [addr, prefix] = ipaddr.parseCIDR(cidr.trim())
    const masked = maskBytes(addr.toByteArray(), prefix)
    return `${ipaddr.fromByteArray(masked).toString()}/${prefix}`
  } catch {
    return null
  }
}

export function hostAddr(value: string): string | null {
  const v = value.trim()
  try {
    if (v.includes("/")) return ipaddr.parseCIDR(v)[0].toString()
    return ipaddr.parse(v).toString()
  } catch {
    return null
  }
}

export function maskToPrefix(mask: string): number | null {
  try {
    const addr = ipaddr.parse(mask.trim())
    if (addr.kind() !== "ipv4") return null
    return (addr as ipaddr.IPv4).prefixLengthFromSubnetMask()
  } catch {
    return null
  }
}

/**
 * True for loopback and link-local addresses (`127.0.0.0/8`, `169.254.0.0/16`,
 * `::1/128`, `fe80::/10`). Kept out of shared Zone grouping so every host's
 * `lo` interface doesn't weld unrelated machines into one `127.0.0.0/8` box.
 */
export function isLocalNoiseIp(value: string): boolean {
  const clean = hostAddr(value)
  if (!clean) return false
  try {
    const parsed = ipaddr.parse(clean)
    const range = parsed.range()
    return range === "loopback" || range === "linkLocal"
  } catch {
    return false
  }
}

/**
 * Numeric sort key for an IPv4 address (so `.2` sorts before `.10` inside a
 * Zone), falling back to Infinity for IPv6 / non-IP strings.
 */
export function ipv4SortKey(ip: string): number {
  try {
    const parsed = ipaddr.parse(ip.trim())
    if (parsed.kind() !== "ipv4") return Number.MAX_SAFE_INTEGER
    const b = parsed.toByteArray()
    return ((b[0] << 24) >>> 0) + (b[1] << 16) + (b[2] << 8) + b[3]
  } catch {
    return Number.MAX_SAFE_INTEGER
  }
}

/**
 * Compact host-portion badge inside a Subnet Zone card:
 *   ip = "10.30.0.11", zone = "10.30.0.0/24" -> ".11"
 *   ip = "10.30.2.11", zone = "10.30.0.0/16" -> ".2.11"
 */
export function shortIpInZone(ip: string, zoneCidr: string): string {
  try {
    const addr = ipaddr.parse(ip.trim())
    const [, prefix] = ipaddr.parseCIDR(zoneCidr.trim())
    if (addr.kind() === "ipv4") {
      const octets = addr.toByteArray()
      if (prefix >= 24) return `.${octets[3]}`
      if (prefix >= 16) return `.${octets[2]}.${octets[3]}`
      if (prefix >= 8) return `.${octets[1]}.${octets[2]}.${octets[3]}`
    }
  } catch {
    // fall through
  }
  return ip
}

function maskBytes(bytes: number[], prefix: number): number[] {
  return bytes.map((b, i) => {
    const bitsBefore = i * 8
    if (prefix >= bitsBefore + 8) return b
    if (prefix <= bitsBefore) return 0
    const keep = prefix - bitsBefore
    return b & ((0xff << (8 - keep)) & 0xff)
  })
}

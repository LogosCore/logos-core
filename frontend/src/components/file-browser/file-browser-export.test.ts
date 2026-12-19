import { describe, expect, it } from "vitest"
import { collectedZipUrl, desktopDavUrl, operationDavUrl, rcloneCopyCommand, sessionDavUrl } from "./file-browser-export"

describe("file-browser-export URL and rclone builders", () => {
  it("builds whole-machine and folder-scoped zip export URLs", () => {
    const whole = collectedZipUrl("sess-123")
    expect(whole).toMatch(/\/sessions\/sess-123\/file-browser\/export\.zip$/)

    const folder = collectedZipUrl("sess-123", `C:\\Users\\Alice`)
    expect(folder).toMatch(/\/sessions\/sess-123\/file-browser\/export\.zip\?path=C%3A%5CUsers%5CAlice$/)
  })

  it("builds absolute session and operation WebDAV URLs with trailing slash", () => {
    const sUrl = sessionDavUrl("sess-123", "https://logos.example:8443")
    expect(sUrl).toContain("/sessions/sess-123/dav/")
    expect(sUrl.startsWith("http")).toBe(true)

    const oUrl = operationDavUrl("op-456", "https://logos.example:8443")
    expect(oUrl).toContain("/operations/op-456/dav/")
    expect(oUrl.startsWith("http")).toBe(true)

    expect(desktopDavUrl("https://logos.example:8443/api/v1/sessions/sess-123/dav/")).toBe(
      "webdavs://logos.example:8443/api/v1/sessions/sess-123/dav/",
    )
    expect(desktopDavUrl("http://localhost:8080/api/v1/sessions/sess-123/dav/")).toBe(
      "webdav://localhost:8080/api/v1/sessions/sess-123/dav/",
    )
  })

  it("builds a ready-to-run rclone copy command", () => {
    const cmd = rcloneCopyCommand("https://logos.example:8443/api/v1/sessions/sess-123/dav/", "./loot")
    expect(cmd).toContain('--webdav-url "https://logos.example:8443/api/v1/sessions/sess-123/dav/"')
    expect(cmd).toContain("rclone obscure")
    expect(cmd).toContain(":webdav: ./loot")
  })
})

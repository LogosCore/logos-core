import { describe, expect, it } from "vitest"
import { collectedZipUrl, desktopDavUrl, fsMachineKey, machineDavUrl, operationDavUrl, rcloneCopyCommand } from "./file-browser-export"

describe("file-browser-export URL and rclone builders", () => {
  it("builds whole-machine and folder-scoped zip export URLs", () => {
    const whole = collectedZipUrl("sess-123")
    expect(whole).toMatch(/\/sessions\/sess-123\/file-browser\/export\.zip$/)

    const folder = collectedZipUrl("sess-123", `C:\\Users\\Alice`)
    expect(folder).toMatch(/\/sessions\/sess-123\/file-browser\/export\.zip\?path=C%3A%5CUsers%5CAlice$/)
  })

  it("computes machine keys matching backend FsMachineKey", () => {
    expect(fsMachineKey("sess-1", "smbios-uuid:abc")).toBe("smbios-uuid:abc")
    expect(fsMachineKey("sess-1", "ephemeral:xyz")).toBe("session:sess-1")
    expect(fsMachineKey("sess-1", "")).toBe("session:sess-1")
    expect(fsMachineKey("sess-1", null)).toBe("session:sess-1")
  })

  it("builds absolute machine and operation WebDAV URLs with trailing slash", () => {
    const mUrl = machineDavUrl("op-456", "win-machine-guid:1234-5678", "https://logos.example:8443")
    expect(mUrl).toContain("/operations/op-456/machines/win-machine-guid%3A1234-5678/dav/")
    expect(mUrl.startsWith("http")).toBe(true)
    expect(machineDavUrl("op-456", "session:sess-123")).toContain("/machines/session%3Asess-123/dav/")

    const oUrl = operationDavUrl("op-456", "https://logos.example:8443")
    expect(oUrl).toContain("/operations/op-456/dav/")
    expect(oUrl.startsWith("http")).toBe(true)

    expect(desktopDavUrl("https://logos.example:8443/api/v1/operations/op-456/machines/session%3Asess-123/dav/")).toBe(
      "webdavs://logos.example:8443/api/v1/operations/op-456/machines/session%3Asess-123/dav/",
    )
    expect(desktopDavUrl("http://localhost:8080/api/v1/operations/op-456/machines/session%3Asess-123/dav/")).toBe(
      "webdav://localhost:8080/api/v1/operations/op-456/machines/session%3Asess-123/dav/",
    )
  })

  it("builds a ready-to-run rclone copy command", () => {
    const cmd = rcloneCopyCommand("https://logos.example:8443/api/v1/operations/op-456/machines/session%3Asess-123/dav/", "./loot")
    expect(cmd).toContain('--webdav-url "https://logos.example:8443/api/v1/operations/op-456/machines/session%3Asess-123/dav/"')
    expect(cmd).toContain("rclone obscure")
    expect(cmd).toContain(":webdav: ./loot")
  })
})

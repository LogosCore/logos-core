import { describe, expect, test } from "vitest"
import { channelOptions, fileOptions, outcomeDetail, outcomeText, REFUSAL_DETAIL, REFUSAL_TEXT } from "./distribution-record-text"

describe("distribution record text", () => {
  test("a grant, with what it left", () => {
    expect(outcomeText({ outcome: "GRANTED", reason: null, downloadsLeft: 1234 })).toBe("Granted · 1,234 left")
    expect(outcomeText({ outcome: "GRANTED", reason: null, downloadsLeft: 0 })).toBe("Granted · 0 left")
    expect(outcomeText({ outcome: "GRANTED", reason: null, downloadsLeft: null })).toBe("Granted")
  })

  test("a refusal, with why", () => {
    expect(outcomeText({ outcome: "REFUSED", reason: "USED_UP", downloadsLeft: null })).toBe("Refused · used up")
    expect(outcomeText({ outcome: "REFUSED", reason: null, downloadsLeft: null })).toBe("Refused")
    // Every reason core gives has words.
    for (const why of Object.values(REFUSAL_TEXT)) expect(why).not.toBe("")
    for (const why of Object.values(REFUSAL_DETAIL)) expect(why).not.toBe("")
  })

  test("the tooltip's detail", () => {
    expect(outcomeDetail({ outcome: "GRANTED", reason: null, downloadsLeft: 1 })).toBe("A download taken off the strategy: 1 download left after it.")
    expect(outcomeDetail({ outcome: "GRANTED", reason: null, downloadsLeft: 0 })).toBe("A download taken off the strategy: 0 downloads left after it.")
    expect(outcomeDetail({ outcome: "REFUSED", reason: "EXPIRED", downloadsLeft: null })).toBe("The strategy was past its end.")
  })

  test("the files filter's options: a shared name told apart", () => {
    const opts = fileOptions([
      { fileId: "11111111-aaaa", fileName: "setup.exe", records: 4 },
      { fileId: "22222222-bbbb", fileName: "agent.zip", records: 2 },
      { fileId: "33333333-cccc", fileName: "setup.exe", records: 1 },
    ])
    expect(opts).toEqual([
      { value: "11111111-aaaa", label: "setup.exe", hint: "11111111", count: 4 },
      { value: "22222222-bbbb", label: "agent.zip", hint: undefined, count: 2 },
      { value: "33333333-cccc", label: "setup.exe", hint: "33333333", count: 1 },
    ])
  })

  test("the channels filter's options", () => {
    expect(channelOptions([{ channel: "http-1", channelKind: "http", records: 3 }, { channel: "old", channelKind: "", records: 1 }])).toEqual([
      { value: "http-1", label: "http-1", hint: "http", count: 3 },
      { value: "old", label: "old", hint: undefined, count: 1 },
    ])
  })
})

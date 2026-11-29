import { afterEach, describe, expect, it, vi } from "vitest"
import { mediaFailure, playableKind, reachable } from "../media-preview"

describe("playableKind", () => {
  it("plays video files", () => {
    expect(playableKind("26d63ea6-656b-433d-9553-6ffa5da48555_clip.mp4")).toBe("video")
    expect(playableKind("demo.MOV")).toBe("video")
    expect(playableKind("movie.mkv")).toBe("video")
  })

  it("plays audio files", () => {
    expect(playableKind("song.mp3")).toBe("audio")
    expect(playableKind("voice.m4a")).toBe("audio")
    expect(playableKind("take.WAV")).toBe("audio")
  })

  it("skips everything else", () => {
    expect(playableKind("photo.png")).toBeNull()
    expect(playableKind("notes.md")).toBeNull()
    expect(playableKind("archive.zip")).toBeNull()
    expect(playableKind("noext")).toBeNull()
  })
})

describe("mediaFailure", () => {
  it("offers a retry when the file did not load", () => {
    expect(mediaFailure({ code: 1 })).toBe("network")
    expect(mediaFailure({ code: 2 })).toBe("network")
  })

  it("offers the download when the browser can't play it", () => {
    expect(mediaFailure({ code: 3 })).toBe("unsupported")
    expect(mediaFailure({ code: 4 })).toBe("unsupported")
    expect(mediaFailure(null)).toBe("unsupported")
  })
})

describe("reachable", () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("asks for one byte and reports a served file", async () => {
    const fetch = vi.fn().mockResolvedValue(new Response("x", { status: 206 }))
    vi.stubGlobal("fetch", fetch)
    expect(await reachable("/api/local/media/a.mp4")).toBe(true)
    expect(fetch).toHaveBeenCalledWith("/api/local/media/a.mp4", { headers: { Range: "bytes=0-0" } })
  })

  it("reports HTTP errors and network failures", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("", { status: 401 })))
    expect(await reachable("/a.mp4")).toBe(false)
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("offline")))
    expect(await reachable("/a.mp4")).toBe(false)
  })
})

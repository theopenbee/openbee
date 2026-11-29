import { describe, expect, it } from "vitest"
import { mediaFailure, playableKind } from "../media-preview"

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

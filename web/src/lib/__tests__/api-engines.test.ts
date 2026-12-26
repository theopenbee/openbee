import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { api } from "../api"

describe("api.engines.models", () => {
  const fetchMock = vi.fn()

  beforeEach(() => {
    vi.stubGlobal("localStorage", { getItem: () => null })
    vi.stubGlobal("fetch", fetchMock)
    fetchMock.mockImplementation(async () => new Response(JSON.stringify({ models: [{ id: "m" }] }), { status: 200 }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    fetchMock.mockReset()
  })

  const requested = () => fetchMock.mock.calls.map(([url]) => url as string)

  it("lists models without an owner", async () => {
    await expect(api.engines.models("pi")).resolves.toEqual({ models: [{ id: "m" }] })
    expect(requested()).toEqual(["/api/engines/pi/models"])
  })

  it("lists a worker's models with its variables", async () => {
    await api.engines.models("pi", { scope: "worker", id: "w 1" })
    expect(requested()).toEqual(["/api/engines/pi/models?worker_id=w+1"])
  })

  it("lists the Bee's models with its variables", async () => {
    await api.engines.models("pi", { scope: "bee", id: "default" })
    expect(requested()).toEqual(["/api/engines/pi/models?bee_id=default"])
  })
})

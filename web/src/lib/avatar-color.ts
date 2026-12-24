const AVATAR_COLORS = 8

export function avatarHash(id: string): number {
  let hash = 0x811c9dc5
  for (let i = 0; i < id.length; i++) {
    hash ^= id.charCodeAt(i)
    hash = Math.imul(hash, 0x01000193) >>> 0
  }
  return hash
}

export function avatarColorIndex(id: string): number {
  return avatarHash(id) % AVATAR_COLORS + 1
}

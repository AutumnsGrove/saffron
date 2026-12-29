// The drawn stand-in for a photo, until a recipe has its own. Colours come from the name, so a
// recipe keeps the same cover on every screen.
export type Cover = { bg: string; food: string; bit: string };

const palettes: Cover[] = [
  { bg: '#5a2b1e', food: '#d5532f', bit: '#f1d9a8' },
  { bg: '#4d3b14', food: '#d99a3d', bit: '#f6d85c' },
  { bg: '#2c2a22', food: '#a5713f', bit: '#e8d3b0' },
  { bg: '#3d2233', food: '#c98a4b', bit: '#e9bd6f' },
  { bg: '#1f3326', food: '#cfd58a', bit: '#6fa35a' },
  { bg: '#452a17', food: '#b9773a', bit: '#f3e3c8' },
];

export function coverFor(name: string): Cover {
  // FNV-1a over the name, folded to a palette.
  let hash = 0x811c9dc5;
  for (const ch of name.trim().toLowerCase()) {
    hash ^= ch.codePointAt(0) ?? 0;
    hash = Math.imul(hash, 0x01000193) >>> 0;
  }
  return palettes[hash % palettes.length];
}

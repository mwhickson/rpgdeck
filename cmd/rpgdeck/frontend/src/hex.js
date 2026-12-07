const SQRT3 = Math.sqrt(3);

export function hexLabel(q, r, radiusCount = 3) {
  return `${String(q + radiusCount).padStart(2, "0")}.${String(r + radiusCount).padStart(2, "0")}`;
}

export function axialToPixel(q, r, radius) {
  const x = radius * (1.5 * q);
  const y = radius * (SQRT3 * (r + q / 2));
  return { x, y };
}

export function hexPolygonPoints(cx, cy, radius) {
  const pts = [];
  for (let i = 0; i < 6; i++) {
    const rad = (Math.PI / 180) * (60 * i);
    const px = cx + radius * Math.cos(rad);
    const py = cy + radius * Math.sin(rad);
    pts.push(`${px.toFixed(1)},${py.toFixed(1)}`);
  }
  return pts.join(" ");
}

export function buildHexGrid(radiusCount = 3, party = { q: 0, r: 0 }) {
  const hexes = [];
  for (let q = -radiusCount; q <= radiusCount; q++) {
    const rMin = Math.max(-radiusCount, -q - radiusCount);
    const rMax = Math.min(radiusCount, -q + radiusCount);
    for (let r = rMin; r <= rMax; r++) {
      const label = hexLabel(q, r, radiusCount);
      const isStart = q === party.q && r === party.r;
      hexes.push({
        q,
        r,
        label,
        state: isStart ? "revealed" : "fogged",
        terrain: "",
        landmark: "",
        encounter: "",
      });
    }
  }
  return hexes;
}
const WORD_BOUNDARY = new Set([' ', '-', '_', '.', ':', '/']);

function isBoundaryAt(text: string, idx: number): boolean {
  return idx === 0 || WORD_BOUNDARY.has(text[idx - 1]);
}

function subsequenceScore(q: string, t: string, startAt: number): number {
  let qi = 0;
  let lastIdx = -1;
  let score = 150;
  let firstIdx = -1;

  for (let ti = startAt; ti < t.length && qi < q.length; ti++) {
    if (t[ti] !== q[qi]) continue;

    // Look ahead slightly to prefer consecutive or word-boundary match when matching next char
    let chosen = ti;
    if (!isBoundaryAt(t, ti) && !(lastIdx >= 0 && ti === lastIdx + 1)) {
      const limit = Math.min(t.length, ti + 12);
      for (let look = ti + 1; look < limit; look++) {
        if (t[look] === q[qi] && isBoundaryAt(t, look)) {
          chosen = look;
          ti = look;
          break;
        }
      }
    }

    if (firstIdx < 0) firstIdx = chosen;
    if (lastIdx >= 0 && chosen === lastIdx + 1) {
      score += 28;
    } else if (isBoundaryAt(t, chosen)) {
      score += 22;
    } else if (lastIdx >= 0) {
      score -= Math.min(8, chosen - lastIdx - 1);
    }
    lastIdx = chosen;
    qi++;
  }

  if (qi < q.length) return 0;
  const span = lastIdx - firstIdx + 1;
  score -= Math.min(80, Math.max(0, span - q.length) * 3);
  return Math.max(10, Math.min(399, score));
}

export function fuzzyScore(query: string, target: string): number {
  const q = query.trim().toLowerCase();
  const t = target.toLowerCase();
  if (!q || !t) return 0;

  if (t === q) return 1000;
  if (t.startsWith(q)) return 800 - Math.min(100, t.length - q.length);

  const idx = t.indexOf(q);
  if (idx >= 0) {
    return 500 + (isBoundaryAt(t, idx) ? 80 : 0) - Math.min(100, idx);
  }

  let best = 0;
  let attempts = 0;
  for (let i = 0; i < t.length && attempts < 12; i++) {
    if (t[i] !== q[0]) continue;
    attempts++;
    const s = subsequenceScore(q, t, i);
    if (s > best) best = s;
  }
  return best;
}

export function matchTier(score: number): number {
  if (score >= 1000) return 4;
  if (score >= 700) return 3;
  if (score >= 400) return 2;
  if (score > 0) return 1;
  return 0;
}

export function scoreHostMatch(fields: string[], query: string): { score: number; tier: number } {
  const tokens = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
  if (tokens.length === 0) return { score: 1, tier: 4 };

  let totalScore = 0;
  let minTier = 4;

  for (const token of tokens) {
    let bestToken = 0;
    for (const field of fields) {
      if (!field) continue;
      const s = fuzzyScore(token, field);
      if (s > bestToken) bestToken = s;
      if (bestToken === 1000) break;
    }
    if (bestToken === 0) return { score: 0, tier: 0 };
    totalScore += bestToken;
    const t = matchTier(bestToken);
    if (t < minTier) minTier = t;
  }

  return { score: totalScore, tier: minTier };
}

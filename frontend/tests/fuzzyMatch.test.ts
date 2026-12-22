import test from 'node:test';
import assert from 'node:assert/strict';
import { fuzzyScore, matchTier, scoreHostMatch } from '../src/lib/fuzzyMatch.ts';

test('fuzzyScore matches subsequences like rpi, 19226, and b827eb', () => {
  const rpiScore = fuzzyScore('rpi', 'Raspberry Pi');
  assert.ok(rpiScore > 0 && rpiScore < 400, `expected fuzzy score in (0,400), got ${rpiScore}`);
  assert.equal(matchTier(rpiScore), 1);

  const ipScore = fuzzyScore('19226', '192.168.0.26');
  assert.ok(ipScore > 0 && ipScore < 400, `expected ip fuzzy score in (0,400), got ${ipScore}`);

  const macScore = fuzzyScore('b827eb', 'B8:27:EB:F2:46:00');
  assert.ok(macScore > 0 && macScore < 400, `expected mac fuzzy score in (0,400), got ${macScore}`);

  assert.equal(fuzzyScore('xyz', 'Raspberry Pi'), 0);
});

test('fuzzyScore tiers strictly rank exact > prefix > substring > fuzzy', () => {
  const exact = fuzzyScore('nas', 'nas');
  const prefix = fuzzyScore('nas', 'nas-main');
  const substr = fuzzyScore('nas', 'office-nas-01');
  const fuzzy = fuzzyScore('nas', 'network attached storage');

  assert.equal(matchTier(exact), 4);
  assert.equal(matchTier(prefix), 3);
  assert.equal(matchTier(substr), 2);
  assert.equal(matchTier(fuzzy), 1);
  assert.ok(exact > prefix && prefix > substr && substr > fuzzy);
});

test('scoreHostMatch handles multi-token queries across fields', () => {
  const fields = ['192.168.0.50', 'Apple 手機', 'Apple, Inc.', '443 https'];
  const hit = scoreHostMatch(fields, 'apple 443');
  assert.ok(hit.score > 0 && hit.tier >= 2);

  const miss = scoreHostMatch(fields, 'apple 3389');
  assert.deepEqual(miss, { score: 0, tier: 0 });
});

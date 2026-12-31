import test from 'node:test';
import assert from 'node:assert/strict';
import { newState, lend, giveBack, held } from '../src/station.js';

test('借出后在手里，归还后不在', () => {
  const s = newState();
  assert.equal(lend(s, { person: '阿梅', packet: '番茄-01', date: '2026-04-01' }).ok, true);
  assert.equal(held(s, '阿梅').length, 1);
  assert.equal(giveBack(s, { packet: '番茄-01', date: '2026-04-20' }).ok, true);
  assert.equal(held(s, '阿梅').length, 0);
});

test('没还回来的种子不能再借给别人', () => {
  const s = newState();
  lend(s, { person: '阿梅', packet: '番茄-01', date: '2026-04-01' });
  assert.equal(lend(s, { person: '老李', packet: '番茄-01', date: '2026-04-02' }).ok, false);
});

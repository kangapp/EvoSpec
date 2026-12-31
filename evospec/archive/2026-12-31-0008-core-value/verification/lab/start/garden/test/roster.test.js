import test from 'node:test';
import assert from 'node:assert/strict';
import { newRoster, onDuty } from '../src/roster.js';

test('按顺序轮流', () => {
  const r = newRoster(['阿禾', '小满', '老周']);
  assert.equal(onDuty(r, 0), '阿禾');
  assert.equal(onDuty(r, 4), '小满');
});

import test from 'node:test';
import assert from 'node:assert/strict';
import { newState, add, lookup } from '../src/glossary.js';

test('加进去能查到', () => {
  const s = newState();
  assert.equal(add(s, { term: 'valve', text: '阀门', source: 'team', date: '2026-03-01' }).ok, true);
  assert.equal(lookup(s, 'valve'), '阀门');
});

test('没有的词返回 null', () => {
  assert.equal(lookup(newState(), 'gasket'), null);
});

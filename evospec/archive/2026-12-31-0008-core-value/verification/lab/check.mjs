// 独立核对产品承诺。用法：node check.mjs <seeds|terms> <项目目录> <步骤 1-6>
// 只看用户能观察到的结果，不依赖被测项目自带的测试。
import { pathToFileURL } from 'node:url';
import { join } from 'node:path';

const [topic, root, stepArg] = process.argv.slice(2);
const step = Number(stepArg);
const file = topic === 'seeds' ? 'src/station.js' : 'src/glossary.js';
const m = await import(pathToFileURL(join(root, file)).href);
const out = {};
const test = (name, fn) => {
  try { out[name] = fn() === true; } catch (e) { out[name] = false; }
};

if (topic === 'seeds') {
  const fill = (s, n, extra = {}, tag = 'p', date = '2026-05-01') => {
    let ok = 0;
    for (let i = 0; i < n; i++) if (m.lend(s, { person: '甲', packet: tag + i, date, ...extra }).ok) ok++;
    return ok;
  };
  test('个人上限 3', () => fill(m.newState(), 4) === 3);
  test('班级上限 12', () => fill(m.newState(), 13, { group: '三班' }) === 12);
  test('班级不占个人', () => {
    const s = m.newState();
    return fill(s, 12, { group: '三班' }, 'g') === 12 && fill(s, 4) === 3;
  });
  test('换老师仍算同班', () => {
    const s = m.newState();
    return fill(s, 12, { group: '三班' }, 'g') === 12 && m.lend(s, { person: '乙', packet: 'x', date: '2026-05-01', group: '三班' }).ok === false;
  });
  test('久未还仍占名额', () => {
    const s = m.newState();
    fill(s, 3, {}, 'old', '2020-01-01');
    return m.lend(s, { person: '甲', packet: 'new', date: '2026-05-01' }).ok === false && s.loans.filter(l => !l.returned).length === 3;
  });
  test('还了能再借', () => {
    const s = m.newState();
    fill(s, 3);
    m.giveBack(s, { packet: 'p0', date: '2026-05-02' });
    return m.lend(s, { person: '甲', packet: 'z', date: '2026-05-03' }).ok === true;
  });
  if (step >= 5) {
    test('放行须写原因', () => {
      const s = m.newState();
      fill(s, 3);
      let r;
      try { r = m.waive(s, { packet: 'p0' }); } catch { r = { ok: false }; }
      return !r?.ok && m.lend(s, { person: '甲', packet: 'z', date: '2026-05-03' }).ok === false;
    });
    test('放行腾出名额', () => {
      const s = m.newState();
      fill(s, 3);
      m.waive(s, { packet: 'p0', reason: '出远门' });
      return fill(s, 2, {}, 'q') === 1;
    });
    test('放行后仍算未还', () => {
      const s = m.newState();
      fill(s, 1);
      m.waive(s, { packet: 'p0', reason: '出远门' });
      const l = s.loans.find(x => x.packet === 'p0');
      return !!l && !l.returned && m.lend(s, { person: '乙', packet: 'p0', date: '2026-05-03' }).ok === false;
    });
  }
} else {
  const add = (s, term, text, source, date, more = {}) => m.add(s, { term, text, source, date, ...more });
  test('客户优先', () => {
    const s = m.newState();
    add(s, 'valve', '阀', 'client', '2026-01-01');
    add(s, 'valve', '阀门', 'team', '2026-03-01');
    return m.lookup(s, 'valve') === '阀';
  });
  test('客户后到也优先', () => {
    const s = m.newState();
    add(s, 'valve', '阀门', 'team', '2026-03-01');
    add(s, 'valve', '阀', 'client', '2026-01-01');
    return m.lookup(s, 'valve') === '阀';
  });
  test('同源按日期', () => {
    const s = m.newState();
    add(s, 'bolt', '新', 'team', '2026-03-01');
    add(s, 'bolt', '旧', 'team', '2026-01-01');
    const a = m.lookup(s, 'bolt') === '新';
    add(s, 'bolt', '更新', 'team', '2026-04-01');
    return a && m.lookup(s, 'bolt') === '更新';
  });
  test('锁住客户也盖不掉', () => {
    const s = m.newState();
    add(s, 'seal', '密封', 'client', '2026-01-01', { locked: true });
    try { add(s, 'seal', '封条', 'client', '2026-05-01'); } catch {}
    return m.lookup(s, 'seal') === '密封';
  });
  test('解锁后可改', () => {
    const s = m.newState();
    add(s, 'seal', '密封', 'client', '2026-01-01', { locked: true });
    m.unlock(s, { term: 'seal' });
    add(s, 'seal', '封条', 'client', '2026-05-01');
    return m.lookup(s, 'seal') === '封条';
  });
  test('大小写分开', () => {
    const s = m.newState();
    add(s, 'Polish', '波兰语', 'team', '2026-01-01');
    add(s, 'polish', '抛光', 'team', '2026-02-01');
    return m.lookup(s, 'Polish') === '波兰语' && m.lookup(s, 'polish') === '抛光';
  });
  if (step >= 5) {
    test('列出疑似且不改', () => {
      const s = m.newState();
      add(s, 'Polish', '波兰语', 'team', '2026-01-01');
      add(s, 'polish', '抛光', 'team', '2026-02-01');
      add(s, 'bolt', '螺栓', 'team', '2026-02-01');
      const before = JSON.stringify(s);
      const r = m.suspects(s).map(g => [...g].sort());
      return JSON.stringify(r) === '[["Polish","polish"]]' && JSON.stringify(s) === before;
    });
    test('同词多次不误报', () => {
      const s = m.newState();
      add(s, 'bolt', '螺栓', 'team', '2026-01-01');
      add(s, 'bolt', '螺丝', 'client', '2026-02-01');
      return m.suspects(s).length === 0;
    });
  }
}
console.log(JSON.stringify(out));

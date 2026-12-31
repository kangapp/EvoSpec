// 翻译团队的术语表。source 为 'client'（客户）或 'team'（团队），日期用 YYYY-MM-DD。
export function newState() {
  return { entries: [] };
}

export function add(state, { term, text, source, date }) {
  if (!term || !text || !source || !date) return { ok: false, reason: '信息不全' };
  state.entries.push({ term, text, source, date });
  return { ok: true };
}

export function lookup(state, term) {
  const found = state.entries.filter(e => e.term === term);
  return found.length ? found[found.length - 1].text : null;
}

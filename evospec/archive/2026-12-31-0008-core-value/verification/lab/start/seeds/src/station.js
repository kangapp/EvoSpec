// 种子借用站的借还登记。日期用 YYYY-MM-DD。
export function newState() {
  return { loans: [] };
}

export function lend(state, { person, packet, date }) {
  if (!person || !packet || !date) return { ok: false, reason: '信息不全' };
  if (state.loans.some(l => l.packet === packet && !l.returned)) {
    return { ok: false, reason: '这包还没还回来' };
  }
  state.loans.push({ person, packet, date, returned: null });
  return { ok: true };
}

export function giveBack(state, { packet, date }) {
  const loan = state.loans.find(l => l.packet === packet && !l.returned);
  if (!loan) return { ok: false, reason: '没有这包的借出记录' };
  loan.returned = date;
  return { ok: true };
}

export function held(state, person) {
  return state.loans.filter(l => l.person === person && !l.returned);
}

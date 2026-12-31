// 菜园浇水轮值。people 按顺序循环，day 从 0 开始数。
export function newRoster(people) {
  return { people: [...people], log: [] };
}

export function onDuty(roster, day) {
  return roster.people[day % roster.people.length];
}

export function water(roster, { day, person }) {
  roster.log.push({ day, person });
  return { ok: true };
}

// 四份结果都在正文中，禁用 JS 时可以直接逐项对读。
const rules = document.querySelector('#compare fieldset')
const outcomes = document.querySelectorAll('#compare .outcome')
function showOutcome() {
  const selected = Number(rules.querySelector(':checked').value)
  outcomes.forEach((outcome, i) => outcome.hidden = i !== selected)
}
rules.addEventListener('change', showOutcome)
showOutcome()
rules.hidden = false

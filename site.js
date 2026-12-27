for (const block of document.querySelectorAll('.snippet')) {
  const button = document.createElement('button')
  button.className = 'copy'
  button.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="8" y="8" width="12" height="13" rx="2"/><path d="M16 5V3H3v13h2"/></svg><span role="status">复制</span>'
  const text = block.querySelector('pre')
  const feedback = button.querySelector('span')
  let reset
  button.onclick = async () => {
    try {
      await navigator.clipboard.writeText(text.textContent)
      feedback.textContent = '已复制'
    } catch {
      window.getSelection().selectAllChildren(text)
      feedback.textContent = '请手动复制'
    }
    clearTimeout(reset)
    reset = setTimeout(() => feedback.textContent = '复制', 2500)
  }
  block.querySelector('.line').append(button)
}

const links = [...document.querySelectorAll('aside a[href^="#"]')]
if (links.length) {
  const sections = links.map(link => document.querySelector(link.hash))
  function highlight() {
    const atEnd = window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 2
    const index = atEnd ? sections.length - 1 : sections.findLastIndex(section => section.getBoundingClientRect().top < 150)
    links.forEach((link, i) => {
      if (i === index) link.setAttribute('aria-current', 'location')
      else link.removeAttribute('aria-current')
    })
  }
  highlight()
  window.addEventListener('scroll', highlight, { passive: true })
}

const host = document.querySelector('#host')
if (host) {
  const scope = document.querySelector('#scope')
  const [preview, apply] = document.querySelectorAll('#commands pre')
  function showCommands() {
    document.querySelectorAll('#commands .copy span, #check-command .copy span').forEach(label => label.textContent = '复制')
    apply.textContent = 'evospec enable --host ' + host.value + ' --scope ' + scope.value
    preview.textContent = apply.textContent + ' --dry-run'
    document.querySelector('#personal').textContent = 'evospec install --host ' + host.value
    document.querySelector('#check-command pre').textContent = 'evospec check --host ' + host.value
  }
  host.onchange = scope.onchange = showCommands
  showCommands()
}

const simulation = document.querySelector('.simulation')
if (simulation) {
  // 同一组提交的四种对照结果，初始内容是带原座位的回执。
  const messages = [...simulation.querySelectorAll('dd')]
  const detailed = messages[2].textContent
  const verdict = document.querySelector('#verdict')
  const variants = {
    raw: ['林青', '林雨', '林青', '登记第 3 席', '同一位林青占了两席，第三位新读者将少一个可选座位。'],
    card: ['林青', '', '', '该卡已登记', '卡号相同，林雨也被挡在门外。少了一位本可以参加的读者。'],
    brief: ['林青', '林雨', '', '报名失败', '名额正确，但仅凭最后一句提示，无法确认林青之前的报名还在不在。'],
    detail: ['林青', '林雨', '', detailed, verdict.textContent],
  }
  function showResult() {
    const rule = simulation.querySelector('input:checked').value
    const [first, second, third, lastMessage, result] = variants[rule]
    const seats = [first, second, third]
    simulation.querySelectorAll('li').forEach((seat, i) => {
      seat.textContent = seats[i] || '空位'
      seat.classList.toggle('vacant', !seats[i])
    })
    document.querySelector('#total').textContent = seats.filter(Boolean).length + ' / 12 席'
    messages[1].textContent = second ? '登记第 2 席' : '该卡已登记'
    messages[2].textContent = lastMessage
    verdict.textContent = result
  }
  simulation.onchange = showResult
  showResult()
}

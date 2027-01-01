// 先保留完整静态正文，再增强为标签页与选句复制区。
let currentCopy
const copyIcon = '<svg class="ico-copy" viewBox="0 0 24 24" aria-hidden="true"><rect x="8" y="8" width="12" height="13" rx="2"/><path d="M16 5V3H3v13h2"/></svg>'
const okIcon = '<svg class="ico-ok" viewBox="0 0 24 24" aria-hidden="true"><path d="m5 12.5 4.5 4.5L19 7.5"/></svg>'

for (const picker of document.querySelectorAll('.picker')) {
  const prefix = picker.closest('section[id]')?.id || 'picker'
  const choices = picker.querySelector('.choices')
  const articles = [...picker.querySelectorAll('article')]
  choices.setAttribute('role', 'tablist')

  const buttons = articles.map((article, i) => {
    const title = article.querySelector('h3').textContent
    const tabId = prefix + '-tab-' + i
    const panelId = prefix + '-panel-' + i
    const button = document.createElement('button')
    button.type = 'button'
    button.id = tabId
    button.setAttribute('role', 'tab')
    button.setAttribute('aria-controls', panelId)
    button.textContent = title
    article.id = panelId
    article.setAttribute('role', 'tabpanel')
    article.setAttribute('aria-labelledby', tabId)
    button.addEventListener('click', () => show(i))
    button.addEventListener('keydown', e => {
      let next = -1
      if (e.key === 'ArrowRight' || e.key === 'ArrowDown') next = (i + 1) % articles.length
      else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') next = (i - 1 + articles.length) % articles.length
      else if (e.key === 'Home') next = 0
      else if (e.key === 'End') next = articles.length - 1
      if (next < 0) return
      e.preventDefault()
      show(next)
      buttons[next].focus()
    })
    choices.append(button)
    return button
  })

  function show(index) {
    articles.forEach((article, i) => {
      const selected = i === index
      article.hidden = !selected
      buttons[i].setAttribute('aria-selected', String(selected))
      buttons[i].tabIndex = selected ? 0 : -1
    })
    resetCopy()
  }

  show(0)
  picker.classList.add('ready')
}

function resetCopy() {
  if (!currentCopy) return
  const selection = window.getSelection()
  if (selection && selection.anchorNode && currentCopy.previousElementSibling.contains(selection.anchorNode)) {
    selection.removeAllRanges()
  }
  delete currentCopy.dataset.state
  currentCopy.querySelector('.copy-label').textContent = '复制原文'
  currentCopy = null
}

for (const quote of document.querySelectorAll('blockquote')) {
  const label = quote.dataset.copyLabel || quote.closest('article')?.querySelector('h3')?.textContent || '提示词'
  const button = document.createElement('button')
  button.type = 'button'
  button.className = 'copy'
  button.setAttribute('aria-label', '复制「' + label + '」提示词')
  button.innerHTML = copyIcon + okIcon + '<span class="copy-label" aria-live="polite">复制原文</span>'
  const status = button.querySelector('.copy-label')
  quote.after(button)
  button.addEventListener('click', async () => {
    resetCopy()
    currentCopy = button
    try {
      await navigator.clipboard.writeText(quote.textContent)
      if (currentCopy === button) {
        button.dataset.state = 'copied'
        status.textContent = '已复制'
      }
    } catch {
      if (currentCopy !== button) return
      const range = document.createRange()
      range.selectNodeContents(quote)
      const selection = window.getSelection()
      selection.removeAllRanges()
      selection.addRange(range)
      button.dataset.state = 'manual'
      status.textContent = '请手动复制'
    }
  })
}

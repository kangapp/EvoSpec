// 正式变更 5 环节水平交互轨（禁用 JS 时自然按序展开全部五环）
for (const track of document.querySelectorAll('[data-stage-tabs]')) {
  const panels = [...track.children]
  const list = document.createElement('div')
  list.setAttribute('role', 'tablist')
  list.setAttribute('aria-label', track.dataset.stageTabs)

  const footer = document.createElement('div')
  footer.className = 'stage-footer'
  const nextBtn = document.createElement('button')
  nextBtn.type = 'button'
  nextBtn.className = 'stage-next'
  footer.append(nextBtn)

  let current = 0
  function choose(index) {
    current = index
    panels.forEach((panel, i) => {
      panel.hidden = i !== index
      tabs[i].tabIndex = i === index ? 0 : -1
      tabs[i].setAttribute('aria-selected', String(i === index))
    })
    const nextIndex = (index + 1) % panels.length
    nextBtn.textContent = index < panels.length - 1
      ? '下一环节：' + panels[nextIndex].dataset.stage + ' →'
      : '回到首环节：' + panels[0].dataset.stage + ' ↺'
  }

  nextBtn.onclick = () => {
    const nextIndex = (current + 1) % panels.length
    choose(nextIndex)
    tabs[nextIndex].focus()
  }

  const tabs = panels.map((panel, i) => {
    const button = document.createElement('button')
    button.type = 'button'
    panel.id ||= 'stage-' + (i + 1)
    button.id = panel.id + '-tab'
    button.textContent = panel.dataset.stage
    button.setAttribute('role', 'tab')
    button.setAttribute('aria-controls', panel.id)
    panel.setAttribute('role', 'tabpanel')
    panel.setAttribute('aria-labelledby', button.id)
    button.onclick = () => choose(i)
    button.onkeydown = event => {
      const map = {
        ArrowRight: (i + 1) % panels.length,
        ArrowLeft: (i + panels.length - 1) % panels.length,
        Home: 0,
        End: panels.length - 1,
      }
      if (map[event.key] === undefined) return
      event.preventDefault()
      choose(map[event.key])
      tabs[map[event.key]].focus()
    }
    list.append(button)
    return button
  })

  track.prepend(list)
  track.append(footer)
  const start = panels.findIndex(p => p.hasAttribute('data-start'))
  choose(start >= 0 ? start : 0)
}

// 话术视图切换（五个实战场景 / 单点快查）
for (const group of document.querySelectorAll('[data-mode-tabs]')) {
  const panels = [...group.children]
  const list = document.createElement('div')
  list.setAttribute('role', 'tablist')
  list.setAttribute('aria-label', group.dataset.modeTabs)

  function choose(index) {
    panels.forEach((panel, i) => {
      panel.hidden = i !== index
      tabs[i].tabIndex = i === index ? 0 : -1
      tabs[i].setAttribute('aria-selected', String(i === index))
    })
  }

  const tabs = panels.map((panel, i) => {
    const button = document.createElement('button')
    button.type = 'button'
    panel.id ||= 'mode-' + i
    button.id = panel.id + '-tab'
    button.textContent = panel.dataset.title
    button.setAttribute('role', 'tab')
    button.setAttribute('aria-controls', panel.id)
    panel.setAttribute('role', 'tabpanel')
    panel.setAttribute('aria-labelledby', button.id)
    button.onclick = () => choose(i)
    button.onkeydown = event => {
      const map = {
        ArrowRight: (i + 1) % panels.length,
        ArrowLeft: (i + panels.length - 1) % panels.length,
        Home: 0,
        End: panels.length - 1,
      }
      if (map[event.key] === undefined) return
      event.preventDefault()
      choose(map[event.key])
      tabs[map[event.key]].focus()
    }
    list.append(button)
    return button
  })

  group.prepend(list)
  const initial = panels.findIndex(panel => '#' + panel.id === location.hash)
  choose(initial >= 0 ? initial : 0)
}

// 五个实战场景工作台
for (const desk of document.querySelectorAll('[data-scene-tabs]')) {
  const panels = [...desk.children]
  const list = document.createElement('div')
  list.setAttribute('role', 'tablist')
  list.setAttribute('aria-label', desk.dataset.sceneTabs)
  list.setAttribute('aria-orientation', 'vertical')

  function choose(index) {
    panels.forEach((panel, i) => {
      panel.hidden = i !== index
      tabs[i].tabIndex = i === index ? 0 : -1
      tabs[i].setAttribute('aria-selected', String(i === index))
    })
  }

  const tabs = panels.map((panel, i) => {
    const button = document.createElement('button')
    button.type = 'button'
    panel.id ||= 'scene-panel-' + (i + 1)
    button.id = panel.id + '-tab'
    const strong = document.createElement('strong')
    strong.textContent = panel.dataset.title
    const small = document.createElement('small')
    small.textContent = panel.dataset.sub || ''
    button.append(strong, small)
    button.setAttribute('role', 'tab')
    button.setAttribute('aria-controls', panel.id)
    panel.setAttribute('role', 'tabpanel')
    panel.setAttribute('aria-labelledby', button.id)
    button.onclick = () => choose(i)
    button.onkeydown = event => {
      const map = {
        ArrowDown: (i + 1) % panels.length,
        ArrowRight: (i + 1) % panels.length,
        ArrowUp: (i + panels.length - 1) % panels.length,
        ArrowLeft: (i + panels.length - 1) % panels.length,
        Home: 0,
        End: panels.length - 1,
      }
      if (map[event.key] === undefined) return
      event.preventDefault()
      choose(map[event.key])
      tabs[map[event.key]].focus()
    }
    list.append(button)
    return button
  })

  desk.prepend(list)
  choose(0)
}

// 单点快查下拉选择器（保留无 JS 时完整展开）
const lookup = document.querySelector('.lookup')
if (lookup) {
  const entries = [...lookup.children]
  const select = document.createElement('select')
  select.setAttribute('aria-label', '按核心能力或只读工具查话术')
  for (const [i, entry] of entries.entries()) {
    const category = entry.dataset.category
    if (select.lastElementChild?.label !== category) {
      const group = document.createElement('optgroup')
      group.label = category
      select.append(group)
    }
    select.lastElementChild.append(new Option(entry.querySelector('h3').textContent, i))
  }
  select.onchange = () => entries.forEach((entry, i) => entry.hidden = i !== select.selectedIndex)
  lookup.prepend(select)
  select.onchange()
}

// 同组手风琴展开时，确保标题不被粘性顶栏遮挡
for (const item of document.querySelectorAll('details[name]')) {
  item.addEventListener('toggle', () => {
    if (!item.open) return
    const { top, bottom } = item.getBoundingClientRect()
    const headerHeight = document.querySelector('header')?.offsetHeight || 72
    if (top < headerHeight || bottom > innerHeight) {
      item.scrollIntoView({ block: 'start' })
    }
  })
}

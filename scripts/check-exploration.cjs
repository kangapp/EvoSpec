// 开发时可选。提供 Playwright 和浏览器后运行 node scripts/check-exploration.cjs chromium 或 webkit。
const assert = require('node:assert/strict');
const {readFileSync} = require('node:fs');
const {resolve} = require('node:path');
const {pathToFileURL} = require('node:url');
const engine = process.argv[2] || 'chromium';
const file = resolve(__dirname, '../examples/exploration/index.html');
const url = pathToFileURL(file).href;

async function check(browser) {
  const errors = [];
  const open = async (javaScriptEnabled, fragment = '', source = url) => {
    // WebKit 的离线模拟还会阻断 file: 导航。加载时禁用所有外部请求，交互期间再打开离线模拟。
    const page = await browser.newPage({javaScriptEnabled, offline:engine !== 'webkit', viewport:{width:1280,height:840}});
    page.setDefaultTimeout(3500);
    page.on('pageerror', error => errors.push(error.message));
    page.on('request', request => { if (request.url() !== source) errors.push(request.url()); });
    await page.route(/^https?:/, route => route.abort());
    await page.goto(source + fragment);
    await page.context().setOffline(true);
    return page;
  };
  const plain = await open(false);
  assert.match(await plain.innerText('body'), /800 笔不一致[\s\S]+300 笔不一致/);
  assert.equal(await plain.locator('button:visible').count(), 0);
  await plain.close();

  const start = await open(true,'#start');
  assert.match(await start.innerText('#mapTitle'), /探索地图/);
  assert.equal(await start.locator('[data-topic]:visible').count(), 2);
  assert.doesNotMatch(await start.innerText('body'), /95%|L7|8,800/);
  await start.click('#next');
  await start.click('#next');
  await start.click('#next');
  assert.match(await start.innerText('#title'), /成功回执/);
  await start.click('[data-view=result]');
  assert.match(await start.innerText('#title'), /500 笔回执/);
  await start.click('#reset');
  assert.equal(await start.locator('[data-topic]:visible').count(), 2);
  await start.close();

  const trial = await open(true, '#trial');
  assert.ok(await trial.isVisible('#lab'));
  assert.ok(await trial.isHidden('#online'));
  await trial.press('#restore', 'ArrowRight');
  assert.match(await trial.innerText('#whatif'), /95%.*200 笔不一致/);
  await trial.close();

  const prototype = await open(false, '', new URL('prototype.html', url).href);
  assert.equal(await prototype.locator('.item:visible').count(), 0);
  await prototype.press('summary', 'Enter');
  assert.equal(await prototype.locator('.item:visible').count(), 2);
  assert.match(await prototype.innerText('details'), /仅结算成功\s*100 笔[\s\S]*仅看板成功\s*100 笔/);
  await prototype.setViewportSize({width:320,height:720});
  assert.ok(await prototype.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await prototype.close();

  const p = await open(true);
  const click = selector => p.locator(selector).click();
  const current = key => p.locator('[data-' + key + '][aria-pressed=true]:visible').getAttribute('data-' + key);
  const sourcesOpen = () => p.locator('#sources').evaluate(el => el.open);
  const text = selector => p.innerText(selector);
  const carry = () => p.inputValue('#carry');
  assert.equal(await current('view'), 'result');
  await click('[data-topic=fulfil]');
  await click('#next');
  assert.equal(await current('cell'),'extra');
  await click('#reset');
  await click('[data-view=explore]');
  await click('[data-step="1"]');
  await click('summary');
  assert.equal(await current('topic'), 'board');
  assert.equal(await p.locator('[data-topic]:visible').count(), 2);
  assert.match(await text('#answer'), /上期少 700/);
  assert.doesNotMatch((await text('body')) + await carry(), /L7|95%|94%|9,500|8,800|不一致|延迟|净少/);
  assert.equal(await p.isHidden('#settledPlot'), true);
  await click('#next');
  assert.equal(await current('step'), '2');
  assert.equal(await current('topic'), 'orders');
  assert.match(await text('#title'), /800.+600/);
  assert.doesNotMatch((await text('body')) + await carry(), /L7|500 笔晚到|延迟归因/);
  for (const [cell, count] of Object.entries({both:'8,800',neither:'400',extra:'100',miss:'700'})) {
    await click('[data-cell=' + cell + ']');
    assert.ok((await text('#cellTitle')).includes(count));
    assert.ok((await carry()).includes(count));
  }
  await click('#next');
  assert.equal(await current('topic'), 'delivery');
  await click('#next');
  assert.equal(await current('step'), '3');
  assert.match(await text('#log'), /截止后/);
  await click('#sandbox');
  assert.match(await text('#log'), /撤回/);
  assert.match(await text('#decision'), /700 笔漏记/);
  assert.match(await text('#cellText'), /暂缓/);
  await click('[data-view=result]');
  assert.equal(await current('topic'), 'delivery');
  assert.match(await text('#title'), /700/);
  assert.equal(await sourcesOpen(), true);
  await click('#back');
  assert.equal(await current('cell'), 'miss');
  await click('[data-cell=extra]');
  await click('#next');
  assert.match(await text('#explain'), /无法|不能/);
  await p.selectOption('#reader','tech');
  assert.match(await text('#cellText'), /消费方/);
  await click('[data-topic=release]');
  assert.match(await text('#explain'), /因果/);
  await click('#back');
  assert.equal(await current('topic'),'fulfil');
  await click('#back');
  assert.equal(await current('cell'),'extra');
  assert.match(await carry(), /测试环境.+技术核验.+100 笔/);

  await click('[data-topic=trial]');
  assert.match(await text('#whatif'), /94%.*300 笔不一致.*净少 100/);
  await p.focus('#restore');
  await p.keyboard.press('ArrowRight');
  assert.match(await text('#whatif'), /95%.*200 笔不一致.*净差为 0/);
  await click('[data-step="1"]');
  assert.match(await text('#note'), /暂不可用/);
  assert.doesNotMatch((await text('body')) + await carry(), /L7|95%|8,800|补回 600/);
  await click('[data-step="2"]');
  assert.equal(await current('topic'), 'trial');
  assert.match(await carry(), /补回 600/);
  assert.doesNotMatch(await carry(), /L7/);
  await click('[data-step="3"]');
  assert.match(await carry(), /测试环境.+补回 600/);
  assert.equal(await sourcesOpen(), true);

  for (const env of ['live','sandbox']) {
    await click('#' + env);
    for (const view of ['explore','result']) {
      await click('[data-view=' + view + ']');
      for (const who of ['ops','tech']) {
        await p.selectOption('#reader',who);
        await p.focus('#restore');
        await p.keyboard.press('Home');
        for (let added = 0; added <= 700; added += 100) {
          if (added) await p.keyboard.press('ArrowRight');
          const result = await text('#whatif');
          const net = added < 600 ? '净少 ' + (600 - added) : added === 600 ? '净差为 0' : '净多 100';
          for (const term of [(89 + added / 100) + '%','漏记 ' + (700 - added),'共 ' + (800 - added) + ' 笔不一致',net]) {
            assert.ok(result.includes(term), term + ' ← ' + result);
          }
          assert.ok((await carry()).includes('补回 ' + added + ' 笔'));
          assert.equal((await carry()).includes('测试环境'), env === 'sandbox');
          assert.equal((await carry()).includes('技术核验'), who === 'tech');
          assert.match(await text('#answer'), /89%/);
        }
      }
    }
  }
  await click('#original');
  assert.equal(await p.inputValue('#restore'),'0');
  await click('#reset');
  assert.equal(await current('topic'),'orders');
  assert.equal(await current('cell'),'miss');
  assert.equal(await p.inputValue('#restore'),'500');
  assert.equal(await sourcesOpen(),false);
  assert.equal(await p.isHidden('#back'),true);

  for (const width of [320,390,760,768,1024,1440]) {
    await p.setViewportSize({width,height:800});
    await p.emulateMedia({colorScheme:width % 3 ? 'dark' : 'light'});
    await click('#reset');
    await click('[data-cell=extra]');
    await click('#next');
    const top = await p.locator('header').evaluate(el => el.getBoundingClientRect().bottom);
    for (const selector of ['#back','#sandbox','#title']) {
      const box = await p.locator(selector).boundingBox();
      assert.ok(box && box.y >= top && box.y + box.height < 800, width + ' 遮挡 ' + selector);
    }
    await click('#back');
    await click('summary');
    await p.locator('#sources').evaluate(el => el.scrollIntoView());
    const before = await p.locator('#sources').boundingBox();
    await click('[data-view=explore]');
    const after = await p.locator('#sources').boundingBox();
    assert.ok(Math.abs(before.y - after.y) < 4, width + ' 切换后依据位置偏移 ' + (after.y - before.y));
    assert.equal(await current('cell'),'extra');
    assert.equal(await sourcesOpen(),true);
    for (const topic of ['orders','trial','release']) {
      await click('[data-topic=' + topic + ']');
      assert.equal(await p.evaluate(() => document.documentElement.scrollWidth > innerWidth),false,'横向溢出 ' + width);
    }
  }
  assert.equal(p.url(),url);
  assert.deepEqual(errors,[]);
  console.log(engine, browser.version(), '断网、静态阅读、看板原型、分组、反证、视角、推演 64 组、宽度 6 档通过');
}

(async () => {
  assert.doesNotMatch(readFileSync(file,'utf8'), /\b(?:https?:\/\/|localStorage|sessionStorage|fetch\(|XMLHttpRequest|WebSocket|eval\(|innerHTML)/);
  const browser = await require('playwright')[engine].launch();
  try { await check(browser); } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });

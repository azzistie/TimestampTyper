# Validate the browser-side semantics of the EXE's keyboard sequence.
# This is not a Windows SendInput or clipboard API integration test.
from playwright.sync_api import sync_playwright
with sync_playwright() as p:
    browser = p.chromium.launch(executable_path='/usr/bin/chromium', headless=True, args=['--no-sandbox'])
    ctx = browser.new_context(permissions=['clipboard-read','clipboard-write'])
    page = ctx.new_page()
    page.set_content('<textarea id="log" wrap="off" style="width:150px;height:70px"></textarea><textarea id="check"></textarea>')
    a=page.locator('#log')
    head='2026-11-25 09:54:30 整理进展和规划\n普通文本\n\n'
    line='2026-11-25 10:19:36 开始干活😀'
    end=len((head+line).encode('utf-16-le'))//2
    for tail in ['', '\n2026-11-25 15:17:28 刷表格']:
        for cut in [0,5,19,len(line.encode('utf-16-le'))//2]:
            a.fill(head+line+tail)
            a.evaluate('(el,pos)=>el.setSelectionRange(pos,pos)',len(head)+cut)
            page.keyboard.press('End')
            page.keyboard.press('Control+Shift+Home')
            assert a.evaluate('el=>el.value.slice(el.selectionStart,el.selectionEnd)')==head+line
            page.keyboard.press('Control+c')
            page.keyboard.press('ArrowRight')
            assert a.evaluate('el=>[el.selectionStart,el.selectionEnd]')==[end,end]
            check=page.locator('#check')
            check.fill('')
            page.keyboard.press('Control+v')
            assert check.input_value()==head+line
            a.focus()
            page.keyboard.insert_text(' [耗时：00:25:06]')
            assert a.input_value()==head+line+' [耗时：00:25:06]'+tail
    browser.close()
print('PASS: 8 Chromium keyboard-selection/copy/collapse cases (wrap off)')

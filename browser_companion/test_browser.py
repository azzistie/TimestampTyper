from pathlib import Path
from playwright.sync_api import sync_playwright

script = Path(__file__).with_name('bridge.js')
with sync_playwright() as p:
    browser = p.chromium.launch(executable_path='/usr/bin/chromium', headless=True, args=['--no-sandbox'])
    page = browser.new_page(timezone_id='UTC')
    page.clock.set_fixed_time(__import__('datetime').datetime(2026, 12, 7, 16, 55, 0, tzinfo=__import__('datetime').timezone.utc))
    page.set_content('<textarea id="log" style="width:150px;height:150px"></textarea><div id="plain" contenteditable="plaintext-only" style="white-space:pre-wrap"></div>')
    page.add_script_tag(path=str(script))
    a = page.locator('#log')
    head = '2026-11-25 09:54:30 整理进展和规划\n搬移/mnt/share的内容\n\n闭环逻辑\n'
    line = '2026-11-25 10:19:36 开始干活😀很长的一行'
    suffix = '\n2026-11-25 15:17:28 刷表格'
    expected = head + line + ' [耗时：00:25:06]'
    for tail in ['', suffix, '\n']:
        for cut in [0, 3, 19, 23, len(line.encode('utf-16-le'))//2]:
            a.fill(head+line+tail)
            a.evaluate('(el, pos)=>el.setSelectionRange(pos,pos)',len(head)+cut)
            page.keyboard.press('Control+Alt+Shift+F9')
            assert a.input_value() == expected+tail, (cut,a.input_value())
            page.keyboard.press('Control+Alt+Shift+F9')
            assert a.input_value() == expected+tail
    a.fill(head+line); a.evaluate('el=>el.setSelectionRange(el.value.length,el.value.length)'); page.keyboard.press('Control+Alt+w'); assert a.input_value()==expected
    a.fill(line); a.evaluate('el=>el.setSelectionRange(2,2)'); page.keyboard.press('Control+Alt+w'); assert a.input_value()==line
    a.fill(''); page.keyboard.press('Control+Alt+Shift+F8')
    import re
    assert re.fullmatch(r'\d{4}-\d\d-\d\d \d\d:\d\d:\d\d',a.input_value()),a.input_value()
    a.fill(''); page.keyboard.press('Control+Alt+q'); assert re.fullmatch(r'\d{4}-\d\d-\d\d \d\d:\d\d:\d\d',a.input_value())
    plain=page.locator('#plain');plain.evaluate('(el,s)=>el.textContent=s',head+line+suffix);plain.focus()
    plain.evaluate('el=>{const s=getSelection();s.collapse(el.firstChild,70)}')
    # Set a precise UTF-16 offset in the current logical line.
    plain.evaluate('(el,pos)=>getSelection().collapse(el.firstChild,pos)',len(head)+10)
    page.keyboard.press('Control+Alt+Shift+F9')
    assert plain.text_content()==expected+suffix,plain.text_content()
    browser.close()
print('PASS: 15 textarea caret/line cases, duplicate prevention, Q timestamp, plain contenteditable W (Chromium)')

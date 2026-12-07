(() => {
  if (globalThis.__timestampTyper9) return;
  globalThis.__timestampTyper9 = true;
  const marker = '[耗时：';
  // Same civil-time difference as the Go implementation (no DST offset).
  function normalizeStampPrefix(s) {
    return s
      .replace(/[\u00ad\u034f\u180e\u200b-\u200f\u2060\ufeff]/g, '')
      .replace(/[\u00a0\u2000-\u200a\u202f\u205f]/g, ' ')
      .slice(0, 19)
      .replace(/\uff1a/g, ':')
      .replace(/\uff0d/g, '-')
      .replace(/[\uff10-\uff19]/g, ch => String.fromCharCode(ch.charCodeAt(0) - 0xfee0));
  }
  function parseStamp(s) {
    const m = /^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2}):(\d{2})/.exec(normalizeStampPrefix(s));
    if (!m) return null;
    const [y,mo,d,h,mi,se] = m.slice(1).map(Number);
    const t = new Date(0); t.setUTCFullYear(y,mo-1,d); t.setUTCHours(h,mi,se,0);
    if (t.getUTCFullYear()!==y || t.getUTCMonth()!==mo-1 || t.getUTCDate()!==d || t.getUTCHours()!==h || t.getUTCMinutes()!==mi || t.getUTCSeconds()!==se) return null;
    return +t;
  }
  const pad = v => String(v).padStart(2,'0');
  function timestamp() {
    const d=new Date(); return `${String(d.getFullYear()).padStart(4,'0')}-${pad(d.getMonth()+1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  }
  function duration(text,pos) {
    let start=pos, end=pos;
    while(start>0 && !/[\r\n]/.test(text[start-1])) start--;
    while(end<text.length && !/[\r\n]/.test(text[end])) end++;
    const line=text.slice(start,end), now=parseStamp(line);
    if(now===null) throw Error('当前行必须以 yyyy-MM-dd HH:mm:ss 开头');
    if(line.includes(marker)) throw Error('当前行已经有耗时');
    const lines=text.slice(0,start).split(/\r\n|\r|\n/);
    for(let i=lines.length-1;i>=0;i--){
      const prev=parseStamp(lines[i]); if(prev===null) continue;
      const d=(now-prev)/1000;
      if(d<0) throw Error('上一条时间晚于当前时间');
      return {end,out:` [耗时：${pad(Math.floor(d/3600))}:${pad(Math.floor(d/60)%60)}:${pad(d%60)}]`};
    }
    throw Error('未找到上一条时间戳');
  }
  function notice(msg) {
    const el=document.createElement('div'); el.textContent='TimestampTyper: '+msg;
    Object.assign(el.style,{position:'fixed',bottom:'18px',right:'18px',zIndex:'2147483647',background:'#222',color:'#fff',padding:'10px 14px',borderRadius:'6px',font:'14px sans-serif',pointerEvents:'none'});
    (document.body||document.documentElement).append(el);setTimeout(()=>el.remove(),3000);
  }
  function inputEvent(el,out) {el.dispatchEvent(new InputEvent('input',{bubbles:true,composed:true,inputType:'insertText',data:out}));}
  function insertTextArea(el, start,end,out) {
    // Native insertion first, preserving undo where browser supports it.
    el.setSelectionRange(start,end);
    if(document.execCommand('insertText',false,out)) return;
    el.setRangeText(out,start,end,'end'); inputEvent(el,out);
  }
  function handle(e) {
    const relay=e.ctrlKey&&e.altKey&&e.shiftKey&&!e.metaKey&&['F8','F9'].includes(e.key);
    const direct=e.ctrlKey&&e.altKey&&!e.shiftKey&&!e.metaKey&&['q','w'].includes(e.key.toLowerCase());
    if(!relay&&!direct)return;
    const w=e.key==='F9'||e.key.toLowerCase()==='w'; e.preventDefault();e.stopImmediatePropagation();if(e.repeat)return;
    try {
      let el=e.composedPath()[0];
      if(el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement && ['text','search','url','tel'].includes(el.type))) {
        if(el.disabled||el.readOnly) throw Error('文本框不可编辑');
        let a=el.selectionStart,b=el.selectionEnd,out=timestamp();
        if(w){if(a!==b)throw Error('请取消选区后重试'); const p=duration(el.value,a);a=b=p.end;out=p.out;}
        insertTextArea(el,a,b,out);return;
      }
      if(el instanceof HTMLElement && el.isContentEditable) {
        let host=el;while(host.parentElement?.isContentEditable)host=host.parentElement;
        const sel=host.ownerDocument.getSelection();
        if(!sel||!sel.rangeCount||!host.contains(sel.anchorNode)||!host.contains(sel.focusNode))throw Error('无法获取编辑器光标');
        if(!w){if(!document.execCommand('insertText',false,timestamp()))throw Error('编辑器拒绝插入');return;}
        // Only plain DOM text: rich layouts, BR-based editors and virtual
        // documents require an editor-specific adapter rather than guessing.
        if(host.children.length!==0)throw Error('此网页使用自定义富文本结构，需适配编辑器');
        if(!sel.isCollapsed)throw Error('请取消选区后重试');
        const prefix=document.createRange();prefix.selectNodeContents(host);prefix.setEnd(sel.anchorNode,sel.anchorOffset);
        const p=duration(host.textContent,prefix.toString().length);
        const walker=document.createTreeWalker(host,NodeFilter.SHOW_TEXT);let n,off=p.end;
        while((n=walker.nextNode())){if(off<=n.length){const r=document.createRange();r.setStart(n,off);r.collapse(true);sel.removeAllRanges();sel.addRange(r);if(!document.execCommand('insertText',false,p.out))throw Error('编辑器拒绝插入');return;}off-=n.length;}
        throw Error('无法定位行尾');
      }
      throw Error('请先点击网页的可编辑文本框');
    }catch(err){notice(err.message);}
  }
  window.addEventListener('keydown',handle,true);
})();

// Construct a private object handle per snapshot. Its references point to the actual
// DOM nodes. Never resolve an old reference to a new node, even with the same id.
({offset, text_offset, prefix}) => {
  const compact = s => String(s || "").trim().replace(/\s+/g, " ");
  const locationAtRead = location.href;
  const selector = 'input,textarea,select,button,a[href],[role=button],[role=link],[role=checkbox],[role=tab],[contenteditable=true]';
  const visible = el => {
    if (!el.isConnected || el.closest('[hidden],[inert],[aria-hidden=true]')) return false;
    const r = el.getBoundingClientRect();
    return r.width > 0 && r.height > 0 &&
      el.checkVisibility({checkOpacity:true, checkVisibilityCSS:true});
  };
  const caption = el => {
    const ids = (el.getAttribute('aria-labelledby') || "").split(/\s+/);
    const refer = ids.map(id => id ? document.getElementById(id)?.innerText : '').join(' ');
    const labels = Array.from(el.labels || [], x => x.innerText).join(' ');
    const input = el.tagName === 'INPUT';
    const title = input && /^(button|submit|reset)$/.test(el.type) ? el.value : null;
    const body = el.matches('button,a,[role=button],[role=link],[role=tab]') ? el.innerText : "";
    return [refer, el.getAttribute("aria-label"), labels, title, body, el.placeholder,
            el.title, el.querySelector("img")?.alt, el.name].map(compact).find(Boolean) || "";
  };
  const kind = el => el.getAttribute("role") || (el.tagName === "INPUT" ? el.type : el.tagName.toLowerCase());
  function identity(el) {
    return JSON.stringify([kind(el), caption(el), el.id, el.name, el.type, el.href,
      el.form?.action, el.form?.id, el.getAttribute("autocomplete"), el.getAttribute("data-id"),
      el.closest('[data-id]')?.getAttribute('data-id'), el.closest('fieldset')?.querySelector('legend')?.innerText,
      el.checked, el.getAttribute('aria-checked'), el.getAttribute('aria-selected'), el.disabled,
      el.getAttribute('aria-disabled'), el.readOnly]);
  }
  function restriction(el) {
    const name = caption(el);
    if (!name || name.length > 160) return "Needs a concise accessible name";
    if (el.matches(":disabled,[aria-disabled=true]") || el.readOnly) return "Disabled or read only";
    const hint = [name, el.id, el.name, el.autocomplete, el.placeholder, el.type].join(' ');
    if (/password|passcode|one.time|verification.code|\botp\b|\bpin\b|security.code|card.number|cc-|cvc|cvv|captcha|secret|token|পাসওয়ার্ড|ওটিপি/i.test(hint)
       || el.matches('[type=file],[type=password],[contenteditable=true]')) return "Private or unsupported field";
    if (el.closest('a[download]') || el.matches('input[type=reset],button[type=reset]')) return "Owner action";
    if (el.matches('a') && !/^https:/.test(el.protocol)) return "Unsupported link";
    const search = el.form && (el.form.getAttribute("role") === "search" || el.form.querySelector('input[type=search]'));
    if ((el.form && el.type === "submit" && !search) ||
        /sign\s*up|register|create (an? )?account|subscribe|delete|purchase|buy now|pay now|place order|agree|accept terms|confirm order|send money|authorize|complete registration/i.test(name))
      return "Owner confirmation";
    return "";
  }
  const elements = () => Array.from(document.querySelectorAll(selector)).filter(visible);
  const key = el => kind(el) + "\n" + caption(el).toLowerCase();
  const rows = elements();
  const counts = new Map();
  for (const el of rows) counts.set(key(el), (counts.get(key(el)) || 0) + 1);
  const refs = new Map();
  const controls = rows.slice(offset, offset + 32).map((el, i) => {
    const name = caption(el).slice(0, 160);
    const state = {kind: kind(el), name};
    const reason = restriction(el) || (counts.get(key(el)) !== 1 ? "Ambiguous name" : "");
    if (reason) return {...state, manual: reason};
    const ref = "e" + prefix + String(i).padStart(2,"0");
    refs.set(ref, {el, signature:identity(el), parent:el.parentNode});
    if (el.tagName === 'SELECT') state.options = Array.from(el.options).slice(0,20).map(x => x.label.slice(0,80));
    if (el.matches('input[type=checkbox],input[type=radio]')) state.checked = el.checked;
    return {...state, ref};
  });
  // Skip input values, contenteditable text and hidden subtrees.
  const walker = document.createTreeWalker(document.body || document.documentElement, NodeFilter.SHOW_TEXT);
  let text = "", visited = 0, node;
  while ((node = walker.nextNode()) && ++visited <= 30000 && text.length < text_offset + 2201) {
    const el = node.parentElement;
    if (!el || el.closest("script,style,textarea,input,select,noscript,[contenteditable]") || !visible(el)) continue;
    const word = compact(node.textContent);
    if (word) text += (text ? " " : "") + word;
  }
  const view = {title:document.title.slice(0,140), origin:location.origin, controls,
    total:rows.length, text:text.slice(text_offset,text_offset+2200), more_text:text.length > text_offset + 2200};
  let expected;
  const fail = msg => { throw Error(msg); };
  function guard(row, name) {
    if (!row || location.href !== locationAtRead) fail("stale");
    const {el, signature, parent} = row;
    if (!visible(el) || parent !== el.parentNode || signature !== identity(el) ||
        caption(el) !== name || restriction(el)) fail("changed");
    if (elements().filter(x => key(x) === key(el)).length !== 1) fail("ambiguous");
    return el;
  }
  function hit(el) {
    const b = el.getBoundingClientRect();
    const x = b.x + b.width / 2, y = b.y + b.height / 2;
    const top = document.elementFromPoint(x,y);
    if (!top || !(top === el || el.contains(top)) || (top !== el && top.closest(selector) !== el))
      fail("covered");
    return [x,y];
  }
  async function act({op, args}) {
    const row = refs.get(args.ref);
    const el = guard(row, args.name);
    el.scrollIntoView({behavior:"instant", block:"center", inline:"nearest"});
    const frame = () => new Promise(resolve => requestAnimationFrame(resolve));
    await frame();
    const a = hit(el);
    await frame();
    const b = hit(guard(row, args.name));
    if (Math.hypot(a[0]-b[0],a[1]-b[1]) > 0.5) fail("moving");
    // Invoke the checked node in this same JS turn. No global mouse coordinates,
    // focus-relative keystrokes or fallback activation if a site ignores it.
    if (op === "click") {
      el.focus({preventScroll:true});
      hit(guard(row, args.name));
      HTMLElement.prototype.click.call(el);
      return {dispatched:true, verify:"Use look to verify the outcome before continuing."};
    }
    if (op === "select") {
      if (!(el instanceof HTMLSelectElement) || el.multiple) fail("wrong_type");
      const choices = Array.from(el.options).filter(o => o.label === args.label && !o.matches(':disabled'));
      if (choices.length !== 1) fail("invalid_choice");
      el.selectedIndex = choices[0].index;
      expected = () => el.selectedOptions[0] === choices[0] && choices[0].label === args.label;
    } else {
      if (!(el instanceof HTMLTextAreaElement || (el instanceof HTMLInputElement &&
          /^(text|search|url|tel|email)$/.test(el.type)))) fail("wrong_type");
      const next = (args.append ? el.value : "") + args.text;
      if ((el.maxLength >= 0 && next.length > el.maxLength) ||
          (el.tagName === "INPUT" && /[\r\n]/.test(next))) fail("invalid_length");
      el.focus({preventScroll:true});
      if (document.activeElement !== el) fail("focus");
      const ev = new InputEvent("beforeinput", {bubbles:true, cancelable:true, inputType:"insertText", data:args.text});
      if (!el.dispatchEvent(ev) || document.activeElement !== el) fail("focus");
      hit(guard(row, args.name));
      const proto = el.tagName === "INPUT" ? HTMLInputElement.prototype : HTMLTextAreaElement.prototype;
      Object.getOwnPropertyDescriptor(proto, "value").set.call(el, next);
      expected = () => el.value === next.replace(/\r\n?/g,"\n");
    }
    el.dispatchEvent(new Event("input",{bubbles:true}));
    if (el.isConnected) el.dispatchEvent(new Event("change",{bubbles:true}));
    return {dispatched:true};
  }
  function verify(ref) {
    const row = refs.get(ref);
    return !!(row && row.el.isConnected && row.parent === row.el.parentNode &&
              identity(row.el) === row.signature && location.href === locationAtRead && expected?.());
  }
  return {view, act, verify};
}

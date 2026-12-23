"""Local regressions for reused DOM nodes, frames and owner takeover."""
import asyncio
import os
import unittest

from playwright.async_api import async_playwright
from engine import DEMO, Live


class LiveRegressions(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        pw = await async_playwright().start()
        self.addAsyncCleanup(pw.stop)
        self.live = Live({DEMO}, demo=True)
        await self.live.start(pw, os.getenv("LIVE_CHROMIUM"), os.getenv("LIVE_VISIBLE") == "1")
        self.addAsyncCleanup(self.live.close)
        await self.live.human({"op": "resume"})
        self.page = self.live.page
        self.agent = self.live.agent

    async def target(self, name):
        view = await self.agent("look", {})
        row, = [item for item in view["controls"] if item["name"] == name]
        return {"ref": row["ref"], "name": name}

    async def test_context_guards(self):
        await self.page.set_content("""<article><span>Item A</span>
            <button onclick="window.opened=true">Details</button></article>
            <input aria-label="City">""")
        ref = await self.target("Details")
        await self.page.locator("span").evaluate("s=>s.textContent='Item B'")
        with self.assertRaisesRegex(ValueError, "changed"):
            await self.agent("click", ref)
        self.assertFalse(await self.page.evaluate("window.opened"))
        ref = await self.target("City")
        await self.page.locator("input").fill("Autofilled")
        with self.assertRaisesRegex(ValueError, "changed"):
            await self.agent("type", {**ref, "text":"Dhaka"})
        self.assertEqual(await self.page.locator("input").input_value(), "Autofilled")
        await self.page.set_content("""<input aria-label="City" oninput="setTimeout(()=>this.value='',700)">""")
        with self.assertRaisesRegex(ValueError, "Readback"):
            await self.agent("type", {**await self.target("City"), "text":"Dhaka"})

    async def test_keyboard_mode(self):
        await self.page.set_content("""<input name="Search" onkeydown="window.keys.push(event.key)">
            <input name="Other"><script>window.keys=[]</script>""")
        args = {"keyboard": True, "text": "abc"}
        await self.agent("type", {**await self.target("Search"), **args})
        self.assertEqual(await self.page.evaluate("window.keys"), list("abc"))
        await self.page.evaluate("""document.querySelector('input').oninput=()=>{
            document.querySelector('[name=Other]').focus()}""")
        with self.assertRaisesRegex(ValueError, "Partial input"):
            await self.agent("type", {**await self.target("Search"), **args})
        self.assertEqual(await self.page.locator("input").evaluate_all("els=>els.map(e=>e.value)"), ["a",""])

    async def test_scoped_controls(self):
        await self.page.set_content("""<iframe srcdoc="<button onclick='parent.frameHits++'>Frame</button>"></iframe>
            <section></section><script>window.frameHits=0;window.down=0;window.hits=0;
            document.querySelector("section").attachShadow({mode:"open"}).innerHTML =
            '<button onpointerdown="window.down++" onclick="window.hits++">Shadow</button>'</script>""")
        await self.agent("click", await self.target("Frame"))
        await self.agent("click", {**await self.target("Shadow"), "pointer":True})
        self.assertEqual(await self.page.evaluate("[window.frameHits,window.down,window.hits]"), [1,1,1])

    async def test_waits(self):
        await self.page.set_content("<div hidden>Ready</div><div>Ready</div>")
        self.assertTrue((await self.agent("wait_text", {"text":"Ready"}))["visible"])
        pending = asyncio.create_task(self.agent("wait_text", {"text":"Done"}))
        await asyncio.sleep(0.1)
        popup = await self.live.ctx.new_page()
        self.assertIs(self.live.page, self.page)
        await self.live.switch(next(k for k,p in self.live.pages.items() if p is popup))
        await self.page.set_content("<div>Done</div>")
        with self.assertRaisesRegex(ValueError, "Context changed"):
            await pending
        await popup.close()
        pending = asyncio.create_task(self.agent("wait_text", {"text":"Missing"}))
        await asyncio.sleep(0.1)
        await asyncio.wait_for(self.live.human({"op":"take"}), 0.5)
        with self.assertRaisesRegex(ValueError, "Context changed"):
            await pending
        self.assertTrue(self.live.owner)

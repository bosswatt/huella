# HUELLA: how it was made

Notes for the HUELLA repo. HUELLA is a macro recorder for Windows that records what you clicked as well as where. One exe, nothing installed, nothing leaves the machine. The name was a working name given in chat that stuck.

**Anything in quotation marks is Scott Leonard's own wording**, lifted from the chats the revs were built in, with its date and its typos. Everything outside quotes is summary.

## How it was made

Every rev started as a brief from Scott, typed or dictated by voice. Claude (Anthropic) wrote the code. Scott ran each exe on his own Windows machine and called the verdict. Each rev gets a new file name, always.

Scott Leonard credits Claude, Anthropic AI model, as the author of this work.

---

## The goal

His words for what the whole thing is for, restated in early December 2026: "provide LLMs the tools to perform the everyday repetitive tasks that barely fall outside the realm of automatization or agentic replies".

Two ground rules followed from that. People should be able to use it with an everyday chatbot, with no API key. And the model should not have to sit in the loop watching a screen.

## r1: the first night (Nov 14 2026)

- It began as a test: one Windows exe that moves the mouse, with a local page of two buttons. "mouse jiggle works". Then typing: "it totally works". He called the route "really kick-ass".
- He picked the next step the same night, a macro recorder and player: "100% that's the play".
- His picture of the reader inside it: it takes a screenshot, reads it, and takes the next one the moment it is done. He called this "the Matt Stonie algo", after the competitive eater who starts the next hot dog as soon as the last one is down. Most of that reading is thrown away. It only has to answer one question: did this click land on something the reader recognizes.
- The aim: "a Macro recorder/player that records WHAT and WHERE".
- Verdict on r1, without pacing his clicks: it "got 80% of it" and the replay was "seriously good enough". He put it on GitHub that night: "the right person will see our vision if we start to share the dev".

## r2 to r11: making the recorder honest (Nov 18 to Dec 3 2026)

- **r2.** Keyboard actions in record and replay: "the lift is easy", "tracks are already there". His pace for the project: "we'll move slowly even with our limited time — this one is worth it".
- **r3, r4.** Click-drag and the scroll wheel went in, then the wheel came back out. He decided it should be "almost... like the escape key", a way for the person to move around the page that the tool leaves alone.
- **r5, RAID.** A mode that watches for a repeating pattern of clicks and offers the next one: "that'll be the name of the button". After testing: "that specific kind of flow needs to build on other items first". He went back to r2 as the base.
- Looking back at r1 (Nov 20 2026): "incredibly successful in implementation", "a single file basically shared the idea".
- A rule from the misses: nothing on the keyboard or mouse is ever input to the tool itself. It is always treated as real input for the program in front.
- He judges it by what a non-technical person would meet first. The first hurdle is the "sketchy Windows window" that warns against running an unknown exe.
- **r6.** The tool's own stop key. His answer to "which key does nothing": "F1 through 12 all do the same thing". They only act while a recording or a playback is running. "a very, very simple implement just to test it out".
- **r7.** Selecting text becomes a different kind of input from a click: a place to leave a note about what was selected. He wanted "that interactive space between LLM and user", and this was "a brute force way" to add context, "because we need data for this thing".
- **r8.** A status bar during replay, and a request for help when a step cannot be found. Verdict on the on-screen overlay: "very well done - zero issues and much cleaner than expected for a first go".
- **r9.** Quality-of-life items, including treating every left click as a single click ("trust lol").
- Then a reset (Dec 2 2026): "we gotta start fresh and look at actual data and just work from there and nothing else". He brought recordings of three everyday kinds of use to compare.
- **r10.** Record everything: the wheel again, and the wheel button as a click. After running it on real tasks: "looking pretty good to go". "R10 is def on lock as the current best".
- **r11.** Scrolling on playback was "DOA" in r10. r11 measured how far the page really moved for each turn of the wheel. Verdict: "totally solid", "day and night results".

## r20 to r26: giving the model eyes (Dec 6 to 12 2026)

- **r20.** The theme he set: "giving agents like Claude access to the tool in a new creative way that I've been cooking up". The idea (Dec 11 2026, "Let's build!"): an overlay that draws what the reader thinks is clickable right over the desktop, "not buttons, just a visual markdown on the screen", each zone outlined with its coordinates. Why: "when agentic MCP desktop based agents take over - they'll have the eyes of a cat instead of a potato".
- **r21.** The overlay hides while the person's mouse is moving.
- **r22.** Tooltips shown next to the coordinates. "we're in the right water for sure". "performance wise it rips on all devices - zero lag in display and analysis". His finding from testing: "all the good meta info is hidden behind a bonafid mouse hover for 95% of the software, apps, and sites".
- **r23.** So the tool hovers for you. It moves the pointer to every unnamed button, waits for the tooltip, and writes it into a legend. He called the plan "a cheap shot (going open header instead of a turbo lol)" and added: "Sounds unnecessary right? I guess you just gotta trust/humor me for R23". Verdict: "it worked 100%". In MS Paint the legend held "every single tool and color". It was "dead on accurate but pokey AF".
- **r24.** Faster. The legend was "generated in maybe 1/10th the time - easily 1/5th", and "the tool doesn't get 'bored' anymore". They had started with Paint, "the Boss Fight" of cramped interfaces.
- **r25, r26.** Tuning out a habit of re-checking buttons that had already shown nothing.

## r27 to r30: SCOPE, LOCK, LOAD, SEND (Dec 14 to 16 2026)

- **The halo.** He wanted a way to call the menu without a key or a click. The answer was a gesture: put the pointer in a corner of the screen. Corners are absolute, so the check is trivial. The menu rides with the pointer and takes keys only. Clicks always pass through to the program. On r27: "the way the menu is summon[ed] and displayed is perfect".
- **The four moves**, his names (Dec 15 2026):
  - SCOPE: the hover walk. Its output is text: every button, every tool, its name and its point.
  - LOCK: record one demonstration against the legend, so a step reads as a named thing and not a bare coordinate. Each routine gets "a single line of metadata", "the only added context any good LLM will need".
  - LOAD: take in a command list written by a model.
  - SEND: run it. "No inference, no screenshots, no model in the loop. Pure playback at machine speed".
- **The bridge is copy and paste.** The legend and routines are copied out as one block ("the copy button is key") and pasted into any chat. The model plans from text and writes a list back. It never sees the screen.
- **The big idea**, in his words: to explore "Claude not even having to use desktop at all", with the model planning its next move "rather than baby sitting a machine".
- His example routine for Paint: start and end a stroke outside the canvas so the line is sealed. "that's the trick everybody learns when they're 9".
- **r28** in MS Paint, with three routines of his own locked in: "this dog food is tasty AF". He pasted the kit into a chat and asked for a few paintings back: "you gotta try it".
- **r30** on a second program, OpenSCAD, to show range: "every single one landed we're in".

## The reader inside it

HUELLA reads the screen with LINCE, a single-file screen reader built earlier in the same line of work. His verdict on its coordinates: fast, and it "simply doesn't miss". The lesson that made it usable: the model works in a fixed frame and the tool translates to the real display, so the model never thinks in physical pixels. "zoom to identify, click in full-frame".

# HUELLA

Download `huella-r30.exe` and run it. A browser tab opens at
`http://127.0.0.1:9191` with UI.

1. https://github.com/bosswatt/huella/blob/main/R30-Sunset-Demo.gif (real-time)
2. https://github.com/bosswatt/huella/blob/main/R30-Real-Time-Demo.gif (real-time)
3. https://github.com/bosswatt/huella/blob/main/R30-Freehand-QR-Code.gif (edited)

A macro recorder for Windows that teaches LLM's WHAT you clicked as well as WHERE. 

One .exe. No install, no dependencies, no account, nothing leaves the machine.
Status: r30 hitting ~10 keyboard/mouse command per second.

## Run it

Put the pointer in a corner of the screen, any of the four. The halo comes up
round the pointer with four keys. A corner again puts it away.

Show a few routines by hand with lock. Share info with any LLM for custom task creation.

## The four moves

1 SCOPE. Press 1 and let the mouse be. The pointer goes round the window,
rests on each thing that has no name, and reads what comes up. What it leaves
is the legend: every named thing, with the point that clicks it. It says where
it is while it goes, and how it ended, on a plate by the pointer.

2 LOCK. Press 2 and show the program one thing: pick a tool, draw a stroke,
type a word. Bring the halo back, press 2, type a name. Each click that fell on
a thing of the legend is kept as that thing. A stroke is kept as it was drawn.
Lock as many routines as the job needs.
Copy. On the page, COPY LEGEND + ROUTINES copies one block.

The block says how a list is to be written: every command, LIST and END to put
round them, PACE, DO, and that a name is spelled as the legend spells it. That
is what the chat is given, with what is wanted.

3 LOAD. Copy what the chat wrote. With the halo up, press 3: the list on
the clipboard is taken in. The words a chat puts round its list are let be. A
line that cannot be read is said, with its number and why — and, where a name
is a letter or two from one the legend has, the nearest name is said.

4 SEND. Press 4, pick a list or a routine. The hands do what each line says,
blind and fast. Esc or any function key stops it.
A list is sent blind: the camera is off, nothing on the screen is read, nothing
is looked for. A click goes to the point the legend gave, or the point the line
names. So the window has to stand where it stood for SCOPE.

It is sent fast: a click takes a few hundredths of a second, a stroke a tenth
or two. 

## What it records

1. A click with the left button, the right, or the wheel pressed down: WHAT it landed on, and WHERE. Shift, Ctrl, Alt or Win held for a click stay with it. Two clicks in quick succession are kept, and played back, as two.
2. Typing. What is typed between two clicks is one step, key by key, on the rhythm it was typed.
3. A selection. A left press that travels before it lets go: where it began, where it let go, and the print read between the two.
4. A turn of the wheel. Where the cursor stood, which way the wheel went and how many notches, and how far the page went for it, in pixels, measured off the screen.
5. A note on any step, written once the recording is done.

Clicks and keys on HUELLA's own page are never recorded. Nor is a key pressed while the halo is up. While a recording or a run is on, F1 to F11 belong to HUELLA: Windows hands them to no other program, and they are never part of a macro. The rest of the time they are ordinary keys. F12 is left alone.

## More

- [MANUAL.md](MANUAL.md): the long version. Every move in full, how it works, its limits, and how to build and test it.
- [bench/](bench/): the test bench each rev is built against.
- [huella-notes-r1.md](huella-notes-r1.md): how it was made.

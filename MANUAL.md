# HUELLA: the manual

The long version, as of r30. The short one is [README.md](README.md); how it
came about is in [huella-notes-r1.md](huella-notes-r1.md).

A macro recorder for Windows that records WHAT you clicked as well as WHERE.

One .exe. No install, no dependencies, no account, nothing leaves the machine.

A normal macro recorder stores coordinates. Move the window and it clicks on
nothing. HUELLA reads the screen while you record, so each click is kept as the
thing it landed on. On playback it finds that thing on the screen as it is now,
and clicks it there.

    1  ON      "Save"                        a button, by its words
    2  ON      box left of "Remember me"     a tick box, by what it stands beside
    3  ON      "see more details"            three words out of a long line
    4  NEAR    "Save" +39, +0                a near miss, tied to the nearest print
    5  AT      1500, 780                     nothing recognised: the point itself
    6  KEYS    quarterly report [ENTER]      what was typed between two clicks
    7  WHEEL   DOWN 3 NOTCHES · 400 PX       a turn of the wheel, and how far the page went

Status: r30. It records clicks, typing, selections and the wheel, and plays them
back on a real desktop. That much has been tried on one machine, mostly in
Chrome, and is still rough. The overlay has been run on Windows machines as far
as r25: its numbers landed where they said, and it kept up with the screen. It
also turned out that Windows has a name for few of the things tried; most
programs keep what a button is for behind the mouse. HOVER is for those. On a
Windows machine it has gone round Paint and the taskbar and come back with a
name for every tool and every colour. It also went back to things it had been
to. Worst on a screen with a picture of itself in it - a recording program's
preview: it went round the things in the picture again and again, and took a
meter's reading for the name of some. r26 is about that. No place is rested on
twice until something is pressed; a picture of the screen is told from the
screen; a name is words; and outside a run the program cannot press anything.
That passes the test bench, the real exe under Wine included, and has not been
run on a Windows machine yet.

r27 gave the program controls of its own, on the screen: the halo. Put the
pointer in a corner of the screen - two of them, one after the other, until
r29 - and a ring comes up round the pointer with the program's keys written
on it. That has been run on a Windows machine: it comes up as asked, and
shows as it should.

r28 puts four moves on those keys, and with them a way of working that has no
model at the screen. SCOPE looks one window over and leaves a legend: every
named thing in it, with the point that clicks it. LOCK records one thing you
show the program how to do, as a routine of its own, each click by the
legend's name for what it fell on. The legend and the routines are one block
of print, copied into any chat with what is wanted. What the chat writes back
is a list of commands in the same form. LOAD takes it in, and SEND runs it:
the hands do what each line says, with nothing read and nothing looked for,
as fast as the program in front takes them. The model is asked once, for the
whole job, and is not there while it is done. That has been run on a Windows
machine, in Paint, and the four moves did their work there.

r29 is what that first use asked for. The halo comes up for any corner of the
screen: one move where there were two. SCOPE says where it is while it goes -
by the pointer, on the halo, on the page - and how it ended: done, nothing
new, nothing there to name, or held up, and by what. Having it say so showed
what it had been quiet about. On a screen where something keeps changing - a
caret blinking in another window is enough, where the reader is slower than
the caret - it waited for the screen to stand still, went round nothing, and
after some seconds called that done, with a legend made of the screen as it
stood with the pointer still on a tool and that tool's label over its
neighbours. SCOPE no longer waits for a screen to stand still, and a legend
is now put away only for another legend, read with the pointer aside.
CLEAR ALL, on the page, wipes the legend, the routines and the lists. And
nothing waits before it begins: the waits on the page were time to put the
right window in front, and the halo is asked for in that window. r29 passes
the test bench, the real exe under Wine included, and has not been run on a
Windows machine yet.

r30 has the block say how a list is written, has LOAD name the nearest thing
where a name is a letter or two off, and puts a click where the button came
up. It has been run on a Windows machine, in Paint and on OpenSCAD. What the
test bench says of it is under "Limits in r30".

## Run it

1. Download [`huella-r30.exe`](huella-r30.exe) from this repository and run
   it. Windows may warn about an unsigned program the first time. A browser
   tab opens at `http://127.0.0.1:9191`. Leave that tab open: it is the
   reader, and it drives a run. It can sit in the background.
2. Press **RECORD** on the page. The recording starts at once. Click, scroll
   and type through the task in any window. Press any function key, **F1 to
   F11**, to end it.
3. Press **PLAY** to run it back. It starts at once, on the screen as it
   stands. Any function key stops a run, and so does **Esc**.
4. Press **OVERLAY** to have every zone the reader finds boxed on the screen,
   with the x,y of its middle beside it - and, where the thing prints nothing of
   its own, what its program calls it. Press it again to take that off.
5. With the overlay on, press **HOVER** and take your hands off the mouse. The
   pointer goes round the things that still have no name, rests on each, and
   what comes up there is read as its name. Touch the mouse or a key and it
   stops.

RECORD adds to the macro that is there. CLEAR empties it.

Or work it from the screen, with the four moves: see the next section.

It clicks and types for real. Watch the first run of anything you record.

Everything typed while recording is kept in the macro as it was typed, a
password included.

## What it records

- **A click** with the left button, the right, or the wheel pressed down: WHAT
  it landed on, and WHERE. Shift, Ctrl, Alt or Win held for a click stay with
  it. Two clicks in quick succession are kept, and played back, as two.
- **Typing.** What is typed between two clicks is one step, key by key, on the
  rhythm it was typed.
- **A selection.** A left press that travels before it lets go: where it began,
  where it let go, and the print read between the two.
- **A turn of the wheel.** Where the cursor stood, which way the wheel went and
  how many notches, and how far the page went for it, in pixels, measured off
  the screen.
- **A note** on any step, written once the recording is done.

Clicks and keys on HUELLA's own page are never recorded. Nor is a key pressed
while the halo is up. While a recording or a
run is on, F1 to F11 belong to HUELLA: Windows hands them to no other program,
and they are never part of a macro. The rest of the time they are ordinary keys.
F12 is left alone.

## What a run does

- It looks for each WHAT on the screen as it is now and clicks it there,
  wherever its window has moved to.
- It waits up to 8 seconds for a thing to show up, so a slow page is not a
  broken macro.
- If the thing never shows up, the run is held at that step and you are asked.
  Click the thing yourself and the run goes on: your click counts as the step.
  Or LOOK AGAIN, NEXT STEP, or STOP. It does not click the old coordinates and
  hope.
- A step recorded as a bare point (AT) is clicked where it was.
- What was typed is typed again, on the same rhythm, into whatever window has
  the keyboard by then.
- A selection is made again.
- The wheel is turned over the same point until the page has gone as far as it
  went in the recording. More on that below.

While a run is on, a bar of HUELLA's own stands along the bottom of the screen:
the step in hand, STOP, RESTART and MOVE. It never takes the keyboard, and it
gets out of the way when the hands have to click where it stands.

## The four moves

Put the program you want worked in front. Put the pointer in a corner of the
screen, any of the four. The halo comes up round the pointer, with four keys
on it. A corner again puts it away.

**1 SCOPE.** Press 1 and let the mouse be. Pressed where the halo came up, in
the corner, it means the window in front; with the pointer moved into a
window first, it means that window. The pointer goes round every thing in
that window that prints nothing and has no name, rests on each, and what
comes up is read as its name. Nothing is pressed, and nothing of the overlay
is drawn on the screen. What it leaves is the legend: every thing of that
window that has a name - the one its program gives Windows, the one that came
up under the pointer, or what it prints - with the point that clicks it. Each
SCOPE makes the legend afresh, for the one window it was asked for in.

It says where it is, all the while, on a plate that goes with the pointer:

    SCOPE: READING THE SCREEN
    SCOPE 3 OF 14, 2 NAMED                       on the third thing of fourteen; two have a name so far
    SCOPE: LOOKING AGAIN, 9 NAMED                a round is over: is anything left?
    SCOPE WAITS: LET THE MOUSE AND THE KEYS BE   in red: what it is held up by

![SCOPE at work over a test page, as the eye has it: a ring round the pointer on the tool it is resting on, and over the ring the plate that says which thing of how many it is on, and how many it has named](Huella-Sample-Scope-r29.png)

When there is nothing left to go round it puts the pointer back where it
found it, and says how it ended:

    SCOPE DONE: 23 NAMED                         in green: the legend is made
    SCOPE: NOTHING NEW - 23 NAMED, AS BEFORE     the legend came out as it was: there was nothing to do
    SCOPE FOUND NOTHING TO NAME HERE: THE LEGEND IS AS IT WAS
    SCOPE GAVE UP: THE SCREEN IS STILL BEING READ
    SCOPE CUT SHORT, IT WAS HELD UP: 9 NAMED

The last three are in red. A window where every thing has its name already
is done in a few seconds. A thing that showed no name the last time is
rested on once more, each time SCOPE is asked for.

A legend is put away only for another legend. A SCOPE that finds nothing to
name - it was asked for over the wrong window - leaves the one there was,
and so does one that never got to read the screen with the pointer aside.
One that was held up after it had - the page stopped reading - makes its
legend of what it read then, and does not call itself done.

Esc stops it, and so does any of F1 to F11, or 1 again with the halo brought
back. What had a name by then is the legend. Stopped in its first second or
two, before it has read the screen, it leaves the legend as it was. While it
is on nothing else can be begun, on the halo or on the page.

**2 LOCK.** Press 2 and show the program one thing: pick a tool, draw a
stroke, type a word. The halo is away and the keyboard is yours. A red ring
stays round the pointer, with a counter that fills as the routine does. Bring
the halo back with a corner and press 2 again. It asks what the
routine is called: type a name, and Enter. Lock as many as the job needs.
Each is kept by itself; the macro is not touched.

Each click of a routine that fell on a thing of the legend is kept as that
thing. A stroke that bends is kept as it was drawn.

**Copy.** On the page, COPY LEGEND + ROUTINES copies one block of print:

    HUELLA r30 · SCREEN 1920x1080 · WINDOW "Untitled - Paint" 1920x1040 AT 0,0
    # a list for SEND is written like this: LIST "a name for it", then one command to a line, then END.
    # CLICK name | CLICK x,y | RCLICK | MCLICK | DCLICK | DRAG x,y x,y ... | MOVE x,y | TYPE "text" | KEY ENTER | KEY CTRL+Z | WHEEL x,y notches
    # WAIT ms | PACE ms | DO "the name of a routine below" | SHIFT+, CTRL+ or ALT+ before a click or a drag
    # a name is one of the legend's, spelled as the legend has it; a list is sent blind and fast. A line beginning with # is a remark.

    LEGEND
    # name, the point that clicks it, what kind of thing it is
    PENCIL          262,84    icon
    FILL_WITH_COLOR 290,84    icon
    RED             880,70    swatch

    ROUTINE "seal a line off the canvas"
    CLICK PENCIL
    DRAG 380,300 1500,300
    END

Paste that into a chat, any chat, with what you want done: *using these tools
and routines, paint a sunset over the ocean*. The routines are also the
pattern: what comes back is a list of commands in the same form.

**3 LOAD.** Copy what the chat wrote. With the halo up, press 3: the list on
the clipboard is taken in. The words a chat puts round its list are let be.
Or paste it into the box on the page and press LOAD there. A line that cannot
be read is said, with its number and why, and then nothing of the list is
kept.

**4 SEND.** Press 4. What there is to send comes up in place of the four
keys, each under a figure: the lists first, the newest of them first, then
the routines. Press the figure. The hands do what the list says, one line
after the other. **Esc**, or any of **F1 to F11**, stops it.

The commands:

    CLICK PENCIL             the left button on a thing of the legend
    CLICK 640,400            or on a point of the screen
    RCLICK, MCLICK, DCLICK   the right button, the wheel pressed down, the left button twice
    DRAG 380,300 1500,300    down at the first point, across to each of the others, and up
    MOVE 640,400             the pointer put there, and nothing pressed
    TYPE "what is typed"
    KEY ENTER                one key, or one under others: KEY CTRL+Z, KEY BACKSPACE x5
    WHEEL 640,400 -3         three notches toward you, down the page
    WAIT 500                 half a second with nothing done
    PACE 30                  from here on, that long between two commands
    SHIFT+DRAG, CTRL+CLICK   any of the first five with Shift, Ctrl, Alt or Win held
    DO "seal a line"         every command of that routine, here

- A list is sent blind. The camera is off, nothing on the screen is read, and
  nothing is looked for: a click goes to the point the legend gave, or the
  point the line names. So the window has to stand where it stood for SCOPE.
- It is sent fast: a click takes a few hundredths of a second, a stroke a
  tenth or two. After a click on a thing of the legend there is a little
  longer, for whatever the button opens. PACE and WAIT are there for a
  program that wants more.
- The keys wait for the mouse. A key - one of its own, a letter, the Shift a
  drag is made under - goes down only when the pointer has been where it is
  for eight hundredths of a second: a click may have changed which program
  has the keyboard, and that takes a moment. Between two clicks nothing
  waits.
- Two clicks on one spot are kept from being a double click: the second
  waits out the time Windows allows for one. DCLICK is how a double click is
  asked for.
- A routine can be sent as well as a list. That is how to see that one does
  what was shown, before a chat is asked to build on it.
- The legend, the routines and the lists are kept in `huella-kit.json`,
  beside the exe.
- CLEAR ALL, on the page, wipes all three - and with them what SCOPE has
  learnt of names, so the next SCOPE goes round every thing afresh. It asks
  to be tapped twice, and cannot be taken back.
- Nothing waits before it begins, on the halo or on the page. Up to r28 a
  recording, a run and a list begun on the page each waited some seconds:
  time to put the right window in front. The halo is asked for in that
  window. What is begun on the page begins with the page in front; and SCOPE
  is not begun from a page that is itself on the screen to be read - it says
  to ask on the halo.

## The halo

The halo is HUELLA's own controls, on the screen, round the pointer.

![The halo over a test page, as the eye has it: the ring round the pointer, its four keys, a box round the tool under the pointer, and over the ring that tool's name in the legend and the x,y that clicks it](Huella-Sample-Halo-r28.png)

It is asked for with the mouse. Put the pointer in a corner of the screen,
any of the four. A corner cannot be missed: the pointer stops there however
hard the mouse is thrown. A corner again puts the halo away.

Up to r28 it took two corners, the top left and then the bottom right: a move
no hand makes in the course of anything else. One corner is easier, and a
hand does go to a corner for other things - to shut a window, for the Start
button. So:

- A click in the corner the halo has just come up for puts it away. The click
  goes where it was going: the hand came for what is in that corner.
- For two seconds after a corner has been answered the other three are not
  heard. A pointer on its way across the screen does not ask twice, and the
  old move, corner to far corner, still asks once.
- It is a hand that asks, with nothing held. A mouse that is dragging
  something into a corner asks for nothing, and neither does a pointer the
  program itself has put there.

It is worked with the keyboard. What is on it:

    1   SCOPE             the window the pointer is in is looked over
        STOP SCOPE        while that is going on
    2   LOCK              a routine is recorded, from this moment
        END LOCK          while one is on - or END RECORDING, for one begun on the page
    3   LOAD              the list of commands on the clipboard is taken in
    4   SEND              what there is to send comes up, each under a figure

- It goes where the pointer goes.
- Nothing on it is pressed with the mouse. Every click, and every turn of the
  wheel, goes through it to whatever is under it. A click made under it while
  a recording is on is part of the macro like any other.
- While it is up the keyboard is the halo's. A key that is on it does what it
  says. Any other key puts the halo away. Neither reaches the program in
  front, and neither is part of a macro.
- The key that put it away is the halo's until it comes up. Held down, it
  types nothing into the program in front. A second key pressed before the
  first is up goes nowhere either. Then the keyboard is yours.
- Shift, Ctrl, Alt and Win are never the halo's: a click under it can be made
  with any of them held. A key pressed under Ctrl or Alt is a chord meant for
  the program in front. It goes there as it is, and the halo goes. A key
  pressed under Win is Windows' own business, and the halo stays: with HALO IN
  SCREENSHOTS at YES, a picture of the screen can be taken with it up.
- A function key is not the halo's either. It does what it always did, and
  the halo goes.
- After 1 it goes: the pointer is the walk's. What stays by the pointer is
  the ring, and over it what SCOPE is doing just now. The halo can be brought
  back with a corner - SCOPE waits while it is up, and says so - and 1 then
  stops the SCOPE. With the halo away Esc stops it, or any of F1 to F11.
- After 2 it goes, and the keyboard is yours. What stays by the pointer takes
  no key: the ring, in red, and the counter. After END LOCK it asks for the
  routine's name, and for that once every key is a letter. Enter keeps the
  name and the halo stays; Esc lets the routine keep the name it was given.
  A LOCK ended with a function key brings the halo up to ask the same.
- After 3 it stays, and says what was loaded or what could not be read.
- After 4 and a figure it goes. It is not up while a list is sent, or while
  the page's own PLAY runs.
- What it has to say when it is away - SCOPE is done, a list was sent - it
  says by the pointer, for a few seconds, and takes no key for it.
- The ring is always round the pointer. Its keys stand round the ring where
  there is room. At an edge of the screen they stop, all together, like a
  thing pushed against a wall: every key stays whole on the screen while the
  ring goes on to the edge with the pointer. So the halo can be read in the
  corner it was asked for from.
- The ring is red while a recording is on.
- HALO, on the page, switches the listening for the corners off and on.
  PUT IT UP, beside it, puts the halo up without them.

### What is under the pointer

Over a thing of the legend the halo says which, by its name, with the x,y
that clicks it, and draws a box round it:

    FILL_WITH_COLOR 290,84

Where the legend has nothing, the reader is asked. While the halo is up the
camera looks and the page reads, as for the overlay. The halo knows what
LINCE makes of the thing under the pointer, and says so over its ring, on
LINCE's colour for that kind of thing:

    BUTTON "Save" 101,367
    LINK "Open the single line dia.." 744,410
    BOX left of "Remember me" 69,314

Its kind, its print - or, where it has none, what it stands beside - and the
x,y that clicks it. It draws a box round the thing as well. Over nothing the
reader knows, it says where the pointer is.

- A thing is taken to be there still while the screen just round its box is
  as it was read. What is inside the box may change - a button that lights up
  under the pointer is the same button.
- When the screen round it changes, the halo says nothing about the thing
  until the next reading.

### Out of every picture

The halo is for whoever sits at the machine. The reader must not read it, and
a click made under it must not be answered from a picture with the halo in
it. So Windows is told to leave it out of every picture of the screen: this
program's own, and every other program's. No screenshot shows it. No program
that records the screen has it.

HALO IN SCREENSHOTS, on the page, puts it in them, for showing it to
somebody. Then this program's own camera has it too, and the halo is a
plainer thing: no frame is taken while it is up, it says nothing of what is
under the pointer, and it comes down for a recording. Nor is anything by the
pointer while SCOPE reads - the plate would be read with the rest, as the
label of whatever the pointer was on: the page says where SCOPE is, and how
it ended is said by the pointer once the camera is off. A Windows older than
10 version 2004 cannot leave a window out of pictures at all. There the halo
is that plainer thing always, and the page says so.

Whether Windows does as it says is looked for where it would show. What the
halo has by the pointer with print on it is held against each of this
program's own pictures, dot for dot, where it stands. Found there twice, a
moment apart, the halo is the plainer thing from then on, and the page says
that Windows did not leave it out. A plate read by the reader while SCOPE
goes round would be taken for the label of every thing the pointer rests on.

## The wheel

A wheel says how far it was turned. Only the screen says what that did. How far
a notch takes a page depends on the program under the cursor, on a setting of
Windows, on how much page is left and on whether the page is there yet.

So HUELLA measures. When a page scrolls, what was on the screen is still on the
screen, a whole number of pixels higher or lower, and that number can be read
off two frames. While recording it is kept with the turn, as `px`. On a run the
wheel is turned on, or back, until the page has gone as far again, and the step
says what came of it:

    400 PX AS RECORDED                  the page is where the recording left it
    400 PX AS RECORDED · 2 MORE TURNS   it took two more turns to get it there
    180 OF 400 PX, NO FURTHER           the page ran out
    PAGE DID NOT MOVE                   three tries, and nothing
    ABOUT 400 PX, PART NOT SEEN         the camera lost the page for a moment,
                                        and that stretch was reckoned
    NOT MEASURED                        the camera could not follow at all

A turn that follows a click or typing waits as long as it waited in the
recording, up to 8 seconds, for the page to be there. A turn is not aimed at a
thing, and it never holds a run.

![The page after a run on a test page that had been cut short: each turn of the wheel says how far the page went](Huella-Sample-Wheel-r11.png)

## The overlay

OVERLAY puts the reader's work on the screen itself. Every zone LINCE finds gets
a box round it, and beside the box the x,y of its middle, in real pixels of the
screen. A thing that prints nothing of its own - a tool drawn as a picture, a
square of colour - gets the name its program has for it as well.

![The overlay over a test page, as another program's screenshot has it: every zone boxed, with the x,y of its middle, names after the numbers where there is room, and the legend in the empty corner - here with the names HOVER read off the labels that came up under the pointer](Huella-Sample-Overlay-r23.png)

It is there for whatever looks at the screen next. A program that works a
desktop from screenshots has to guess where to click from a picture, often a
shrunken one. With the overlay on, every picture it takes already says where
the things to click are, and the two numbers that click each of them.

- It is switched on and off on the page and nowhere else. It starts off.
- Nothing on it can be pressed. Where there is no mark there is no window, and
  the screen shows through.
- The point a number names is always left clear of every mark, so a click sent
  to that point lands on the thing itself.
- A mark stands only while the screen round it is as it was read. Where the
  screen changes the mark comes down at the camera's next look, and the next
  reading puts it up again where its thing stands now. The other marks do not
  move. A wrong number is worse than no number.
- Where the screen goes back to what was read - a label that came up over a
  thing and went, a button drawn afresh that looks as it did - the mark goes up
  again without waiting for anything else to change.
- A few pixels changing inside a box, a caret blinking in a field, do not take
  its mark down. A film gets no marks for as long as it plays.
- While a recording or a run is on the overlay stands aside. It comes back when
  that is over.
- While the mouse is on the move the overlay is out of its way. It is still on:
  the reader goes on reading, every mark is kept and watched, and nothing is
  drawn. A third of a second after the mouse has come to rest the marks are
  back, as the screen is then. On the move means carried, the way a hand carries
  a mouse. A pointer set down somewhere in one go, which is how most programs
  place it, leaves the overlay where it is.
- − and + beside the button set how large the print is: digits 10, 13, 20, 26,
  30 or 39 pixels tall. It starts at what suits the display, 10 at 100%.
- CLICKS GO THROUGH, beside those, chooses between two kinds of window. More on
  that below.
- NAMES, LEGEND and HOVER, beside that, are the next two sections.

The colours are LINCE's own: red for print, blue for a link, green for a button
or a field, amber for an icon, violet for a box or a swatch, grey for a picture.

The overlay has to be in other programs' pictures and out of HUELLA's own, and
Windows has no setting for that: a window is hidden from every camera or from
none. So the overlay is a window like any other to a camera, cut down to the
shape of its marks, and HUELLA's own camera sees it too. But HUELLA knows where
each mark stands, and what the screen showed there before the mark went up, so
in every frame it puts those pixels back before the frame is read
(`overlay.go`). Should that ever fail - marks it has taken down that will not
leave the screen, or the reader found reading the overlay's own numbers - the
overlay switches itself off and the page says why.

### What the software calls them

The reader finds a pencil drawn on a button and can say where it is. It cannot
say that it is the pencil. The program that drew it can: every program tells
Windows what its parts are called, for the people who have the screen read out
to them, and it is most often the same word as on the little label that comes
up when the mouse rests on the thing. With NAMES at YES, HUELLA asks Windows
what stands at the middle of each zone that has no print of its own, and writes
the answer after the number:

    875,639 Lavender        784,214 Pencil (P)

- Only what prints nothing is asked after. A button with its name written on it
  has said it already.
- The keys that work a thing follow its name in brackets, where its program
  tells Windows which they are.
- A name is written only where there is room left for it. Every number is
  placed first; no name costs a mark its number, its own or a neighbour's.
- A name is taken only where the thing Windows names is about the size of the
  zone. The name of the window the zone is in, or of the tool bar it is on, is
  not the zone's name.
- A name longer than 28 characters is cut. A letter the overlay's type does not
  have - it has the Western European ones - is written as `?`.
- A thing that had no name is asked after again when it is read ten seconds
  later or more. A program that has only just started often says nothing the
  first time.

LEGEND puts up one table of every thing on the screen that has a name, each
with the number that clicks it. It stands in the largest stretch of the screen
where there is nothing at all, and it is in one of two orders: A TO Z, or AS
THEY STAND on the screen, read like a page. Press LEGEND to go from OFF to the
one, to the other, and back to OFF.

Where things stand close together - a row of tools, a block of colours - there
is no room beside each for its name. The legend is where those names are.

- It stays where it stood for as long as that place is empty. A table that
  jumps about cannot be read.
- With large print, or a full screen, it lists what it has room for and says
  how many more there are. Where there is room for none, the page says so.
- It steps aside for a little over half a second whenever anything is pressed,
  typed, turned or moved. The legend is large, and what comes up wholly under
  it no camera can see; whatever comes of a click or a key, the camera gets a
  clear look at it before the legend is back.

The asking is not done by HUELLA itself. It goes into the other program and
back, and a program that has stopped answering would hold up whoever asks. So
HUELLA starts a second copy of its own exe that does nothing else
(`names_windows.go`): it is handed points and answers with names. If it does
not answer within a second and a half it is stopped: it is waiting on a
program that has stopped answering, and would wait for good. That program is
left alone for half a minute - its things keep their numbers and get no names
- and a new helper asks after the rest. If nothing answers at all, HUELLA
leaves the names be for a minute, says so on the page, and carries on with the
numbers. The helper has no window, sends nothing to any program but the
question, and ends when HUELLA does.

### What comes up under the mouse

Most programs tell Windows nothing. What a button is for is behind the mouse:
rest the pointer on it and a small label comes up beside it, or a line at the
foot of the window says what it does. With HOVER on, HUELLA does what a person
would. It puts the pointer on each thing that prints nothing and still has no
name, waits a moment, and reads what comes up. That is the thing's name from
then on: on its plate where there is room, and whole in the legend.

    260,84 Play (Space)        Play (Space) - Start the simulation   260,84

It is the one thing HUELLA does with the mouse outside a run, so it is hedged
about:

- It is switched on, on the page, each time the program starts. The browser
  remembers the other switches; not this one.
- Only the pointer moves. No button is pressed, no key, no wheel turned. That
  is not left to care: outside a run the hands refuse to press, whoever tells
  them to.
- Only while your hands are off the mouse and the keys, and have been for two
  and a half seconds. The moment the pointer is found anywhere but where HUELLA
  put it, or anything is pressed, typed or turned, it stops where it is and the
  mouse is yours. It goes on when they have been let be again.
- A button of the mouse held down is a hand at the mouse for as long as it is
  held, whether the mouse moves or not: a finger resting on the arrow of a
  scroll bar, a thing half dragged. The pointer is let be until the button has
  been up for those two and a half seconds.
- It goes round sixteen things at a time. For a round the marks are off the
  screen, so that nothing is in a label's way; after it they are back for a
  second and a half, with what was learnt, before the next.
- If the pointer lies on something when a round is to begin, it is first put
  where there is nothing: a label that is up already could not be seen to come
  up.
- Between two rounds the pointer is only put out of the way, where it lies on
  nothing. When there is nothing left to go round it is put back where it was
  found - once, and there it stays.
- It rests on a thing no longer than it has to. A label is taken the moment it
  has stopped changing - the camera has looked again and found the screen the
  same - and the pointer goes on to the next thing.
- A thing that shows nothing is given up after two and a half seconds. Once the
  labels of a window have been seen to come, it is given up sooner: after three
  times as long as the slowest of them took to begin, and no sooner than 1.8
  seconds. It keeps its number and gets no name.
- No place is rested on twice. Where the pointer has rested, that place is
  done with - whatever came up there, and whatever the thing in it looks like
  afterwards - until something has been pressed, typed or turned, by you or by
  a run. Nothing else puts another thing in a place, so a screen nobody touches
  is gone round once. A mouse that is only moved opens nothing.
- After a press, what stands in a place is tried again if it is not what stood
  there before. A thing with the very pixels of one that showed nothing is not,
  until ten minutes have gone by as well.
- Switch HOVER off and on, and it has forgotten where it has been. That is how
  to have a screen gone round afresh.
- A name read under the pointer stays with its place while nothing is pressed.
  Where the thing there differs by a hair from one reading to the next, it
  keeps the name, and the pointer does not go back for it.
- A thing that looks the same as one that showed nothing is taken to show
  nothing, and is passed over: a row of empty squares costs one wait, not one
  each. The same means the same size to a pixel or two, the same colours in
  the same measure, and the same colour in each ninth of it, to within a hair.
  A look whose label has once come up is never given up that way.
- Only things about the size of a button are tried - no wider or taller than a
  hundred pixels or so at 100% - and only those Windows had no name for.
- A picture is told from a thing, in two ways. A picture of the screen on the
  screen - a preview, a screen being shared, a magnifying glass - shows the
  things of the screen again, each smaller by one and the same measure and each
  where that measure puts it. Five things with such a copy, and whatever stands
  among the copies is a picture. And what changes when HUELLA takes its own
  marks down, with nothing else done, is a picture too: of this screen with the
  marks in it, or one that moves.
- That is not taken on trust. Four such pictures are rested on like anything
  else, after the things of that round. If none of them shows anything, the
  rest are left alone, and stay so whatever is pressed. If one has a label,
  pictures are things on this screen and all of them are gone round.
- A name is words. A line with more figures in it than letters - a meter, a
  clock, a count, where the pointer is - is not taken for one. Nor is print
  that is there in one picture and gone in the next.

What has come up is told from what was there by the screen itself. The page
keeps the picture a round began with. While the round is on it reads no
picture whole - on a large screen that reading was most of the time a round
took. Of every later picture it takes the
parts that are no longer the same and hands each to the reader once more by
itself, at twice the size: a label's print is small, and the reader makes more
of it larger. New print by the pointer is the label; its first line is the
name, and a second line goes with it. Where nothing comes up by the pointer,
one new line anywhere else in the same window is taken - the line at the foot
of it - if it comes up within a second of the pointer. A line that comes later
came by itself: it is no name, and print in that place is not taken for one
again. So with print that changes while a round is only being watched, before
the pointer has moved. Where a great part of the screen changes at once,
nothing is read: the round ends, and the place the pointer was in is not
rested on again for ten minutes.

A round begins with a look at the screen as it is, marks and all. Then the
marks come down, and the screen is read again: that second reading is what the
round is measured against, and what differs between the two is how a picture
is known.

A name read this way is kept by what its thing looks like, for as long as the
program runs. Go round a program's tools once, and they have their names
whenever they are on the screen again.

Windows has two kinds of window to offer for the overlay, and neither is all
one could wish. CLICKS GO THROUGH, on the page, chooses.

    YES   a click, or a turn of the wheel, goes to whatever is under the
          overlay as if the overlay were not there, marks and all. Most ways
          of taking a screenshot have this kind of window in the picture. The
          plainest way can leave it out - on Windows 10 it does - and some
          programs still use that one. This is how it starts.
    NO    the overlay is in every picture of the screen, however it is taken.
          But where it has a mark it is a window like any other: a click or a
          turn of the wheel that falls exactly on a line of a box, or on a
          number, stops there. Where print stands in close lines, the lines of
          the boxes fill most of the room between them.

If a program's screenshots do not show the overlay, set it to NO.

Neither kind covers the whole screen. The window stops one row of pixels short
of the foot of it, and nothing is drawn on that row: a window that covers the
screen is, to Windows, a program running full screen, and the taskbar gets out
of its way.

## How it works

    huella-r30.exe                             the browser tab
    --------------                             ---------------
    camera  looks about 10 times a    frame -> LINCE reads it: print, buttons,
            second; a screen that has          fields, icons
            not changed is not a frame
    ears    the mouse buttons, the    click -> "was that a zone I recognise?"
            wheel, and the keyboard
            while recording
    hands   SendInput: the mouse,  <-  step    "it stands at 748,454 now"
            the wheel and the keys

The reader asks for the next frame the moment it has finished the last one, so
it goes as fast as the screen can be read and no faster. Most of what it reads
is thrown away. A reading matters only when a click lands: the click is answered
from the last frame taken before it, which is what was on the screen when the
hand decided.

The reader is LINCE (`cadena-lince-r3.html`, included as is): one HTML file that
turns a screenshot into click zones. It is offline and deterministic. No model
and no network at run time. The program listens on 127.0.0.1 only. Its hands
move only while a run is on - and, with HOVER switched on, the pointer alone,
while nobody else is at the mouse. The halo moves nothing: it looks where the
pointer is, and takes the keys it says it takes for as long as it is up. Outside a run they cannot press a button,
press a key or turn the wheel: they ask, at the last moment, whether a run is
on, whoever has told them to. Letting go is never refused.

The overlay is drawn by the program, not by the page. The page hands over each
reading: the zones, and the frame they were read from. The program works out
which marks stand and where each number goes, draws them - the print dot by
dot, so that it knows every pixel of it - and takes them out of its own
camera's pictures. It also looks where the pointer is, many times a second, and
draws nothing while the mouse is being carried about. Looking is all it does:
it takes nothing from the mouse.

The halo is drawn by the program too (`halo.go`): three small windows that
take no click and no key, each shown as a picture - every pixel, and how solid
each pixel is. One is the box round the thing under the pointer, one the ring,
one the keys with what the halo says over them. To follow the pointer a window
is given a new place; it is drawn again only when what it says has changed,
or when part of it was off the screen where it stood. The keys it takes are
taken the way the function keys are: Windows is asked to hand them to this
program and to no other, for as long as the halo is up, and after that until
the key that put it away has come up. Such a press is heard of twice. Windows
hands it over, and the ears find the key down. Whichever is first has it acted
on, once; and it is the halo's to its end, whichever that was - a key the ears
are slow to find, or never find, is no part of a macro for that.

A corner is noticed where the pointer is looked at already, to place the
halo: more than a hundred times a second. The look that finds the pointer in
a corner, after one that found it in none, is the asking. Where the program
has only just put the pointer there itself - SCOPE puts it back where it
found it, and that may be a corner - it is no asking.

The four moves are in `kit.go`, and each is something the program could do
already, asked for another way. SCOPE is HOVER's walk, with the overlay
switched on for it and nothing of the overlay drawn; it is given one window,
and ends when the walk has nothing left to go round. It reads with the
pointer aside. A label stays up for as long as the pointer rests on its
thing, and lies over whatever stands next to that thing: a reading taken then
has the label's print as a thing, and not what is under it. So when SCOPE
takes the pointer it first puts it where nothing stands by it - a place with
nothing drawn in it, if there is one near - keeps it there between rounds and
after the last, makes the legend of the reading taken then, and only then
puts the pointer back where a hand left it. HOVER begins a round only when the
newest picture of the screen has been read. SCOPE does not hold out for
that: where something on the screen keeps changing, there is a newer picture
before the last has been read as often as the reader is the slower of the
two, and such a walk never begins. SCOPE goes by a reading of the screen as
it has stood since the hands came off it and since the pointer was last put
anywhere, whatever has blinked since. What it says of itself is worked
out from the walk as it stands - which thing it is on, of how many, how many
names it has learnt since it began, what it is waiting for - and shown three
ways: on a plate by the pointer, which is two of the halo's windows put to
that use; over the halo's ring while the halo is up; and on the page, which
is told each time the words change. LOCK is a recording whose steps are lifted out of the macro as
it ends and written as commands: a click is held against the boxes of the
legend, and while the left button is down the ears say where the pointer is,
so a stroke keeps its way. A list is read line by line into those same
commands. SEND is a run that the program makes itself, where the page makes
every other: the camera is off, and the hands are told a point, a button, a
key - each press carrying its own point, as on any run. The run's bar is off
the screen while the list is sent. A command done under a held key - SHIFT+DRAG - has the
pointer put where it begins first, and the key pressed after: and no key of a
list goes down until the pointer has been in its place a moment. Under Wine
that is the difference between a chord and half of one. There, a pointer that
comes into a window lets go of every Shift, Ctrl and Alt that only a program
is holding: with the key pressed first, SHIFT+CLICK was a plain click thirty
times of thirty when the pointer came from another window, and CTRL+END sent
straight after a click that brought it there was END five times of thirty.
With the key pressed after, and the wait, neither happened once in ninety.
Windows is not known to do the same, and has not been tried.

The print is the "fixed" type of the X Window System, 8x13 bold and 10x20,
which its makers put in the public domain. It is in the exe (`type.go`); no
font of the machine's is used, so a plate looks the same on every Windows.

How far a page went is not the reader's business. The program measures that
itself, off the same frames (`scroll.go`): it looks at a band of the screen
around the cursor and finds where each row of it has gone in the next frame.
Where it cannot tell, it says so and gives no number. A wrong number would have
a run put the page in the wrong place.

## The macro file

Every recording is saved as `huella-macro.json` beside the program and loaded
again at the next start. COPY MACRO puts the same text on the clipboard. A
click looks like this:

    {
     "id": 1, "gap": 908, "x": 208, "y": 214, "button": "left", "count": 1,
     "screen": [1920, 1080], "win": "Notes", "read": true,
     "what": { "kind": "on", "type": "button", "text": "Save", "whole": true,
               "dx": 0, "dy": 0, "box": [173, 197, 242, 230], "nth": 0, "of": 1 }
    }

`x`, `y` is WHERE. `what` is WHAT: the words to find again, and `dx`, `dy` from
the middle of their box to the click. `nth` and `of` say which one, when the
same words stand in several places. `gap` is the pause before the step, in ms.

A turn of the wheel:

    {
     "id": 7, "gap": 1500, "x": 1200, "y": 900, "screen": [3840, 2160],
     "win": "Notes", "wheel": { "dy": -360, "n": 3, "ms": 39, "px": 400 },
     "read": true
    }

`dy` is how far the wheel went, 120 to a notch; minus is toward you, down the
page. `n` is how many moves it came in and `ms` how long they took. `px` is how
far the page went. It is left out where that could not be measured.

And typing:

    {
     "id": 6, "gap": 1200, "win": "Notes", "typed": "ok [ENTER]",
     "keys": [ { "vk": 79, "k": "O", "t": 0, "ms": 80 },
               { "vk": 75, "k": "K", "t": 150, "ms": 75 },
               { "vk": 13, "k": "ENTER", "t": 400, "ms": 60 } ]
    }

The file explains itself: the `note` at its top says what every field means.

It is plain text on purpose. A person can check what a macro will do before it
runs, and a language model can read one as a set of instructions.

## Limits in r30

r30 says in the block how a list is to be written: LIST and END round it, every
command there is, PACE, DO, and that a list is sent blind. A chat that has only
the block now knows the full grammar. LOAD names the nearest thing in the
legend when a name is one or two letters off — the legend is read off a screen,
and now and then a letter is read wrong. And a click, and a stroke, end where
the button came up: until r29 each was put where the pointer was at the moment
the program noticed the change, which was late when the hand moved on. r30 has
those from the hook, which is told of a button the moment it changes. The page
says how many presses were placed each way.

When r30 was built only part of the bench was run on it: the kit bench as far
as its last section, 123 checks, with no failure. The whole bench has been run
on it since, as it stands in this repository. The stand-in half is 599 checks
across its five benches, and all pass; one of them, in the last section of the
kit bench, failed in one run of four and passed in the other three. The Wine
half is 143 checks, and all pass, on a build that is the exe in this
repository byte for byte.
On a Windows machine r30 has been run by its owner: in Paint, which is what
the GIFs in this repository show, and on OpenSCAD (`huella-notes-r1.md`). The
list below is as it was written before that, and has not been gone through
again.

What the four moves did on a real Windows machine, in Paint, in r28, with the
default PACE of 20 ms: 100 commands in 13.6 s, 67 in 6.9 s, 433 in 33.9 s.
Three of the 433 were bucket-fill clicks that never landed — their PACE was
15 ms. For a list where every click must land, PACE 30 or more.


- The primary screen only.
- The four moves have been run on one Windows machine, in Paint, as r28. What
  r29 changes has not been run on one: the corners, what SCOPE says and where
  it says it, CLEAR ALL, and beginning with no wait.
- One corner is easier to ask with than two, and easier to ask with by
  mistake. A hand that goes to a corner and clicks there puts the halo away
  with that click. One that only passes through a corner has the halo up, and
  it stays up, going where the pointer goes, until a corner or a key puts it
  away - a key that is then not typed. HALO, on the page, switches the
  corners off.
- Nothing waits before it begins. A recording begun on the page has in it
  whatever is done to put another window in front, and a run or a list begun
  there starts on the screen as it stands, the page in front. LOCK and SEND
  on the halo begin in the window that is meant.
- SCOPE rests once more, each time it is asked for, on every thing that
  showed no name the last time: a window with twenty such things takes it
  twenty rests to say there is nothing new.
- What SCOPE says while it goes is by the pointer only where Windows can keep
  the halo out of pictures of the screen - Windows 10 version 2004 and later
  - and HALO IN SCREENSHOTS is at NO. Elsewhere the page says it, and only
  the end is said by the pointer.
- CLEAR ALL cannot be taken back. Copy the block first if any of it is
  wanted.
- On a screen that never stands still SCOPE goes round all the same, and
  slower: a label is then taken a second after its time is up, where on a
  still screen it is taken the moment it has stopped changing.
- A key tapped in the quarter of a second after the walk has put the pointer
  on its next thing goes unnoticed by the walk, and the walk goes on: for
  that long, what Windows counts as done at the keys is taken for the move.
  The mouse moved, or a button of it pressed, always stops the walk. Esc and
  F1 to F11 always stop SCOPE.
- A list is sent to points of the screen. Move the window, or change its
  size, after SCOPE, and a click goes to where a thing was. SCOPE again.
- The legend is of one window, as it stood when SCOPE went over it. What a
  menu holds while it is shut is not in it; open the menu and SCOPE again, or
  show the way in with a routine. A thing with no name is not in it either: a
  click on one is kept as its point.
- Two things with the same name are told apart by a number: `RED`, `RED_2`.
- The pauses of a routine are not kept. A list that opens a menu and clicks
  in it at once may be ahead of the menu: put a WAIT between.
- DRAG is the left button. F1 to F11 cannot be sent: they stop a run.
- LOAD takes print off the clipboard, and nothing else.
- A name typed on the halo, and the signs in what a routine typed, are read
  as a US keyboard has them. TYPE in a list types the letters themselves,
  whatever the keyboard.
- SCOPE needs the page open, as the overlay does: the reader is in it. With
  the page shut it says inside three seconds that no reading has come, and
  gives up after twelve. Where the page stops reading while SCOPE is on,
  SCOPE says in red that it waits for the screen to be read, and gives up
  after three quarters of a minute - after six seconds where it knows of
  nothing left to go round.
- SCOPE reads with the pointer put where the reader has found nothing - on a
  place with nothing drawn in it, where one is near. Where none is, the
  pointer may lie on a thing the reader makes nothing of, one drawn in hair
  lines, and that thing's label would be read into the legend as a thing.
- The halo has been run on one Windows machine, as r27 and r28: it came up
  for the two corners it then took, and showed as it should. What that has
  not said: whether Windows does leave its three windows out of every
  picture, and how it sits with display scaling.
- The corners are those of the primary screen. With a second screen beside
  it, the pointer does not stop in a corner the two screens share: it has to
  be brought there. Three or four pixels off the corner count as in it.
- While the halo is up no key reaches the program in front, the first key of
  a word included. Typing with the halo up puts the halo away and loses that
  one key - and the next, where it goes down before the first is up.
- A program that has taken a key for itself the way the halo takes its keys
  gets that key as well as the halo. The page says how many such keys there
  were, the last time.
- With a program run as administrator in front, Windows lets a HUELLA that is
  not run so hear nothing of the keyboard. The halo's keys come to it another
  way, handed over by Windows, and are expected to work it there as they do
  anywhere. That has not been tried.
- The halo is in no screenshot and no recording of the screen, unless HALO IN
  SCREENSHOTS is at YES - and then it reads nothing. To show somebody the
  halo with what it says of the thing under the pointer, photograph the
  screen.
- A program that shows this screen on another machine - a remote desktop -
  takes pictures of it, and gets none of the halo either. On the screen's own
  cable it is there: a KVM that takes the picture off the HDMI has it.
- What the halo says of the thing under the pointer is the newest reading. A
  reading takes a third of a second on a screen of 1920x1080, and more on a
  larger one: after the screen has changed, the halo says nothing of a thing
  for that long.
- A thing whose surroundings change while it stays where it is - a row that
  lights up, wider than the thing in it - is let go of until the next reading.
- A thing that goes, where the screen just round its box is the same without
  it - a line of print on an empty page that is scrolled away - is still said
  to be there until the next reading.
- The box round a thing is not drawn where the thing fills a third of the
  screen or more.
- With HOVER on, the pointer is walked while the hands are off the mouse, and
  the halo goes with it.
- A key of the halo that cannot be had just now - 4 with nothing to send, 1
  while a recording is on - does nothing. The halo stays.
- A thing is found again by its print. A macro recorded on a page whose print
  changes, such as today's feed or a count of unread mail, will not find it
  tomorrow.
- A big screen is slow to read: about a third of a second for a changed frame at
  1920x1080, about 1.4 seconds at 3840x2160. Work faster than that and the
  reader falls behind. A step that still says READING on the page has not been
  read yet: wait for it before COPY MACRO.
- End a recording with a function key, or keep the HUELLA page in a browser
  window of its own. A click on its tab in a window shared with your work is
  recorded like any other.
- The measure of the wheel needs something to go by. A film filling most of the
  screen around the cursor, a page that jumps most of a screen between two looks
  of the camera, or lines that all look alike under the cursor leave a turn
  without a distance. It is then played back by its notches alone.
- A page that moves for a reason of its own while the wheel turns, such as more
  of it loading in, is recorded as it moved on the screen. That can be less than
  the wheel asked for, or the other way.
- A wheel turned sideways is recorded and played back by its notches. It is not
  measured.
- Small print (capitals under about 7 px tall), print over photographs and print
  cut off by a window edge are left alone rather than guessed.
- Tested with Chrome as the browser.
- The overlay's numbers are real pixels of the screen. A program that is shown
  a shrunken picture of the screen, and clicks in that picture's own pixels,
  has to scale them.
- A program that photographs one window, not the screen, does not get the
  overlay in its picture.
- Where things stand close together - a row of icons, lines of small print -
  some are boxed without their number. There was no room for it. Fewer than
  before: the print is smaller. Their names, where they have any, are in the
  legend.
- The names have been tried under Wine only, on plain Windows buttons. HUELLA
  asks the older of Windows' two ways of naming things (Active Accessibility),
  because that is the one Wine answers; on a real Windows it is answered for
  the programs built the newer way as well - Paint, a browser's page, an Office
  ribbon - but how well, only a real machine can say.
- A program gives a name only if its makers gave it one. Pictures on a web
  page, a game, a program that draws its whole window itself: often nothing.
- Asking a program for its names makes some programs switch on their aids for
  screen readers - a browser does - and they are a little slower for it until
  they are closed. NAMES at NO asks nothing.
- A program run as administrator does not answer a HUELLA that is not: Windows
  keeps the two apart. Its things keep their numbers and get no names.
- The legend hides the stretch of screen it stands on, from every camera. What
  comes up wholly under it without anything having been pressed or moved - a
  notice in a corner - is not seen until something is.
- The legend comes down and goes up again whenever what it lists changes. On a
  screen that keeps changing it flickers.
- HOVER has been run on one Windows machine, as far as r25: on Paint, on the
  taskbar, and on a screen with a picture of itself in it. What r26 changed -
  a place done with until something is pressed, pictures told from things,
  what counts as a name, a round begun with the marks still up - has been
  tried on the stand-in and under Wine only. The test for a picture of the
  screen has also been run on a photograph of that Windows screen: it took
  fifty of the fifty-one things in the preview for pictures, and nothing
  outside it.
- A place the pointer has rested in is not gone to again until something is
  pressed. What comes to stand there by itself - a page that goes on loading,
  a notice - is not tried until then. HOVER off and on has it tried at once.
- A thing that showed nothing while its window was at the back may show a
  label once the window is in front. It has the pixels it had, and is not
  tried again for ten minutes - or until HOVER has been off and on.
- What is taken for a picture is not rested on. Real things that stand to
  others on the screen as smaller copies - the same tools at two sizes, in the
  same order - are taken for pictures. Four are tried; if those four happen to
  show nothing, the labels of the rest are not read. HOVER off and on tries
  four again.
- A picture of the screen is known only by five things in it that are, like
  the things they show, about the size of a button. A picture with fewer is
  gone round like anything else: each thing in it once.
- A picture of the screen that shows HUELLA's marks large enough to be read
  makes the overlay switch itself off, with the reason: it cannot tell its own
  numbers in a picture from its own numbers.
- On a screen with a picture of itself in it the marks may not come to rest:
  marks on the picture, the picture of those marks, marks on that. A round
  waits two seconds for them and then begins as it can.
- A thing the pointer is left lying on is lit by it, as often as not, and lit
  it is by its pixels another thing, without a name: its mark shows the number
  alone until the pointer is taken off it.
- A thing that looks the same as one that showed nothing is not tried. If it
  has a label all the same, that label is not read - until something has been
  pressed and ten minutes have gone by, or HOVER has been off and on.
- A label that is slower to come than three times the slowest seen in its
  window, and slower than 1.8 seconds, is not waited for.
- While a round is on, the pointer is where HUELLA put it - on a button, as
  likely as not. A click, a tap on a touchpad or a turn of the wheel made
  without first moving the mouse lands there. It stops the round; it is not
  taken back. Move the mouse first, or switch HOVER off, before the machine is
  used again.
- A key, or a notch of the wheel, that comes within a third of a second of
  HUELLA's moving the pointer is not told from that move and does not stop the
  round; the next one does. A move of the mouse and a press of one of its
  buttons are heard at any time.
- A resting pointer sets off whatever a program hangs on it: a preview of a
  window, a menu that opens by itself, a film that starts. Nothing is pressed,
  but such things come up, and go when the pointer moves on.
- For a round the marks are off the screen. A program that photographs the
  screen in the middle of one gets no marks, and may get a label. HOVER is for
  going round a program once; switch it off before something else is to work
  from the marks.
- A label in very small print - capitals under about 7 px - is not read. Nor
  is one that has gone again within half a second.
- A label with more figures in it than letters - "x2", "100%" - is not taken
  for a name.
- Where nothing comes up by the pointer, a line of words that changes by
  itself elsewhere in the same window can still be taken for what the thing
  is called, if it happens to change within a second of the pointer coming. A
  line of figures cannot. And once print has been seen to come up by itself in
  a place, nothing in that place is taken - a real line at the foot of the
  window included, if that is where it was.
- The names HOVER reads are kept while the program runs. They are not saved.
- Where another program holds or moves the pointer - some remote-control
  tools do - a round is stopped as by a hand. After three such stops running
  HUELLA lets the pointer be for twenty seconds before it tries again.
- With CLICKS GO THROUGH at YES, a program that copies the screen the plainest
  way (BitBlt without CAPTUREBLT) may not get the overlay in its picture: on
  Windows 10 it does not. At NO, a click or a turn of the wheel that falls
  exactly on a mark stops there; only the points the numbers name are kept
  clear.
- A program that carries the pointer across the screen a little at a time, as a
  hand does, has the overlay out of its way as a hand has. A screenshot it takes
  sooner than a third of a second after the pointer has come to rest has no
  marks in it.
- What Windows itself draws above every window - the Start menu, for one - may
  cover the marks drawn for it.
- While the overlay is on, the camera looks about ten times a second and every
  changed frame is read, for as long as it is on. On a big screen that keeps
  changing, that is steady work for the machine.
- The reader is the browser tab. A browser that puts a background tab to sleep
  stops the overlay's reader with it: marks come down as the screen changes and
  do not come back until the tab is awake again.

## Build it

    GOTOOLCHAIN=go1.24.7 CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o huella-r30.exe .

Go 1.24.7 and its standard library, nothing else. This line gives
`huella-r30.exe` as it is in this repository, byte for byte: the same
toolchain gives the same bytes. Its sha256:

    b209dcc06349bdaecb67b26a08a6277d92ee0a55ced37418abcef4459a723d40

`GOTOOLCHAIN` has a newer Go fetch that one. Where the Go at hand is 1.24.7 it
changes nothing.

## Test it

`bench/` holds the checks each rev is built against. They run on Linux.

    cd bench
    ./run.sh .. sim     # the real page against a stand-in for Windows
    ./run.sh .. wine    # the real exe under Wine, with Notepad to work on

The bench builds the exe as a release is built, with the same Go, and prints
the head of its checksum: for the source as it stands here, the one above.

The stand-in is the program itself with a made-up screen, mouse, keyboard and
hands in place of Windows, and the real page in headless Chrome. For the wheel
it has a page that scrolls, and then a real browser page under its hands. For
the overlay it paints the marks into its camera's pictures, as a real screen
has them there. Under Wine the real exe records and replays in Notepad, and the
bench changes how many lines Windows scrolls for a notch between the recording
and the run: the page is to end on the same line all the same. The overlay is
put up over Notepad there, and the X server's own picture of the screen stands
for the picture another program would take. For the names the stand-in is asked
in Windows' place; under Wine a small window of buttons that print nothing
(`bench/wintools/palette`) is put up, and the real exe, its helper and Wine's
own accessibility layer have to come back with what each is called. Then a
second such window is put up that has stopped answering: its things are to go
without names, the other window's are to have theirs, and HUELLA is to wait on
neither. For HOVER the stand-in brings a label up under a pointer at rest - a
picture of print drawn by a browser, as a label is - and keeps a list of every
place the hands put the pointer. Under Wine the palette has labels of Windows'
own and, for this, no names, and keeps a list of every press its buttons get:
the real exe is to move the real pointer over it, read each label off the
screen, press nothing, let the pointer be while a button of the mouse is held
down, and give the mouse up to a hand that takes it. On the stand-in a round
is also timed: it is to read no picture whole, to be on its way from a thing
well inside a second where the label took half of one to come, and to rest on
one of six empty squares that look the same and pass the other five over.
And with the pointer left lying on a thing: it is to be put back there once,
when all is done, and stay.

For the halo the stand-in stands its three pictures on its screen where the
program puts them, shows them to the eye, and keeps them out of every
camera's picture, its own included, unless it is told it is a Windows that
cannot. It hands the halo the keys it takes, and keeps a list of every key
that reached the window in front. The pointer is put in each of the four
corners, and near them, and dragged into one with a button down. The halo is
to come up for a corner and for nothing less, with its keys whole on the
screen in every one of the four; to be put away by that corner again; to hear
nothing of the other three for two seconds, so that the move of r27 and r28 -
corner to far corner - asks once; and to be put away by a click in the corner
it came up for and by no click anywhere else. Its ring is to go where the pointer goes, to the very
edge, and its keys are to stop, whole, at the edges; it is to say what stands
under the pointer, box it, keep hold of it when a
caret comes up inside it and let go the moment the page round it is another
page; to lock a routine apart from the macro, with its ring and its counter
by the pointer the while, ask for the routine's name and type it; to offer
what there is to send and send what is picked; and to be put away by any
other key. No key pressed while it is up is to reach the window in front or a
recording; a click made under it is to do both.
The stand-in can make the ears slow to hear of a key, or deaf to it, and can
hand a held key over every time the keyboard repeats it: whichever way round
a press is heard of, it is to be the halo's once, and to its end.
Under Wine the real exe makes its three windows by the same calls as on
Windows, and the real pointer is put in each corner of the real screen, and
a real click made in one.
Wine cannot leave a window out of pictures, so there the halo is the plainer
thing it is on an old Windows - which is also how the test sees it: in the X
server's picture of the screen. Its keys are taken there as on Windows:
Return, pressed with the halo up, is to put the halo away and leave Notepad
with as many lines as it had. Wine's table of keys is slow to show a key
that Windows has already handed over, which is how the key that began a
recording first got into it: there 2 is made to begin a LOCK seven times, and
is to be in none of them.

For the four moves the stand-in has a clipboard, and logs every letter the
hands type. On its desk of tools with labels, SCOPE is asked for in a window
that is the left of the screen: the pointer is to go to nothing outside it,
nothing of the overlay is to be drawn and nothing pressed, and the legend is
to have every tool whose label came up, by a name a command can write, and
the buttons that print their own. A routine locked after that is to have its
clicks by those names, and a stroke that bends by the points where it turns.
The block the page copies is loaded back as it is. A list comes in wrapped as
a chat wraps it; another has six lines that cannot be read, each of which is
to be said, and none of it kept. A list is sent: every press, letter and turn
of the wheel is to be where and in the order its lines say, with the camera
off and no bar on the screen; two clicks on one spot are to be half a second
apart; a key that follows a click, the Shift a drag is made under and a letter
typed after it are each to go down no sooner than the wait after the pointer
was put there, and the second of two clicks at once; Esc and F5 are each to
stop a list in the middle of a wait. Then SCOPE
is asked for with the pointer left on a button whose label lies over the
print of that button and the next: both are to be in the legend all the same,
the label's print is not, the first move of the pointer is to a place where
it lies on nothing, and its last is back to the button - once with things to
go round, and once with a name from the software for every thing, where the
walk itself never moves the pointer. (The stand-in built before this was
looked for put `SAVE_YO`, `IR_CHANGES` and `EL` in the legend there, and
neither button.) A key touched while it goes is to stop the walk and no more:
it goes on to its end, and the pointer is put back where it was found before
the key, not on the tool the key found it on. And while SCOPE is on a recording, a run and the overlay's
switches are asked for and are not to take; F5 and Esc are each to stop it;
and Esc with the halo up is to put the halo away and no more.

Since r29 what SCOPE says of itself is looked at too. While it goes: the
words, in order, by the pointer and on the page - and nothing by the pointer
where the camera cannot be kept from it. With nothing to go round it is to
be done inside three seconds; where the legend came out as it was it is to
say NOTHING NEW, and only there; over a window with nothing in it to name it
is to say so in red, and the legend there was is to stay; and with the page
shut it is to say inside three seconds that no reading has come, and after
twelve that it gave up. Asked for in a corner, it puts the pointer back in
that corner when it is done, and that is to bring up no halo. CLEAR ALL is
tapped once, which is to clear nothing, and twice: no legend, no routine and
no list are to be left on the page, in the block that is copied or in the
file, and the next SCOPE is to go round every thing afresh. The page's own
SCOPE is to begin at once, and not at all from a page that is itself on the
screen to be read.

Three things more are made to go wrong. The page's readings are dropped on
their way to the program, once after SCOPE's first and once in the middle of
a round: SCOPE is to say in red that it waits for the screen to be read, and
to give up - after three quarters of a minute with the legend as it was, or
after a few seconds, cut short, with a legend of what it had read with the
pointer aside - and each time to put the pointer back. A caret is made to
blink on the stand-in's screen while the reader is slowed to a sixth of its
speed, so that there is always a newer picture than the one that has been
read: SCOPE is to go round every thing all the same, and its legend is to be
whole. (A stand-in built without that, as r28 was, never went round
anything there.) And the stand-in is made a Windows that says it leaves the
halo out of pictures and does not: the program is to find its own plate in
its own picture inside two seconds, show nothing by the pointer from then
on, and make a legend with nothing of the plate in it.

Under Wine the
real exe does all four on the window of buttons with labels of Windows' own:
SCOPE with the real pointer on one of its tools, whose label comes up against
the row of inks, a routine locked with real clicks and named on the real
keyboard, a list put on the real clipboard (`bench/wintools/clip`), loaded
with 3 and sent with 4. The buttons say what was pressed and in what order,
and Notepad what was typed - at the end of its text, which is where CTRL+END
puts it if Ctrl is still down when End arrives. That is where the label was
first seen in the legend's way: with the pointer put back on the tool before
the legend was made, the real exe had one ink of the four. SCOPE is left to
finish four times in all there. The first is to say where it is and end
DONE, in green, on the real screen. By the second the list has put Notepad
in front of the buttons and left a caret blinking in it: SCOPE is to say in
red that it found nothing to name, without waiting for the caret, and the
legend is to be as it was. For the third the buttons are in front again:
NOTHING NEW. And the fourth, after CLEAR ALL on the page, is to go round
every thing afresh, the caret blinking beside it, and make the same legend
anew.

Since r26 the stand-in can also show a part of its screen again, at half the
size, in another part - marks and all, as a preview does - and bring up a
label that is gone again at the camera's next look. A place is to stay shut
when the thing in it changes its pixels, open when a key has been pressed and
not when the mouse has only been moved; a line of figures, a late line at the
foot of the window and a flicker are to name nothing; of six pictures four are
to be rested on, last, and two not at all, pressed key or no; and the hands,
told to press four ways with no run on, are to refuse four times. Under Wine a
third small program (`bench/wintools/mirror`) shows the part of the real
screen with the two windows of buttons again, at half its size, twenty times a
second: the real exe is to rest the real pointer on four of the things in that
picture at the most, leave the rest alone, and then be done.

Neither is Windows. `bench/run.sh` says what is needed to run them and what
only a real machine can tell. It also says what Wine itself gets wrong: Wine
9.0 can leave two threads of one program waiting on each other inside its own
display code when another program starts. The bench knows that state when it
finds it, and runs the Wine half again.

## License

Public domain, under the Unlicense. See `LICENSE.txt`.

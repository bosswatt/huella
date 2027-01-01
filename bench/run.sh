#!/usr/bin/env bash
# The HUELLA test bench.   ./run.sh <folder with the source files> [sim|wine|all]      from here:  ./run.sh .. sim
#
# Needs: Linux, Go 1.21 or later, Node with Playwright, Google Chrome, Xvfb, xdotool, ImageMagick and Wine
#        (on Ubuntu:  apt-get install -y --no-install-recommends wine wine64 xdotool imagemagick).
#        HUELLA_CHROME says where Chrome is, if not at /usr/bin/google-chrome; HUELLA_PLAYWRIGHT where Playwright is,
#        if Node cannot find it by name. What the bench makes goes to ./work, or to HUELLA_WORK.
#        The program is built with the Go a release is built with, go1.24.7, fetched where the Go here is another:
#        the checksum printed for huella.exe is then the release's own. HUELLA_GO names another Go; local is the one here.
#
# sim   builds the stand-in - the program with a made-up screen, mouse, keyboard and hands in place of Windows - and runs
#       the real page against it in headless Chrome. Everything but Windows itself is under test here. sim-test.js
#       is the recorder and the player as they were; scroll-test.js is how far the page goes for a turn of the wheel:
#       a stand-in page that scrolls, and then a real browser page under the stand-in's hands; overlay-test.js is
#       the overlay: the stand-in paints its marks into the camera's pictures, as a real screen would have them there;
#       halo-test.js is the halo: the stand-in stands its three pictures on its screen, shows them to the eye, keeps them
#       out of every camera's picture unless told it is a Windows that cannot, and hands the halo the keys it takes.
#       kit-test.js is the four moves - SCOPE, LOCK, LOAD, SEND: the stand-in brings a label up under a pointer at
#       rest, has a clipboard, and logs every press and every letter of its hands.
# wine  builds the real exe and runs it under Wine on a virtual screen, with Notepad to work on. xdotool is the hand:
#       it presses the mouse and the keys at the X server. witness.exe - a second program with a hook of its own on the
#       mouse - and probe.exe - which asks Notepad what line stands at the top - say what happened. probe.exe also
#       changes how many lines Windows scrolls for a notch, between a recording and a run of it: the page is to end on
#       the same line all the same. For the overlay, the X server's own picture of the screen (ImageMagick's import)
#       stands for the picture another program would take, and probe.exe says whose window is at a point - and that
#       the overlay's window stops short of covering the screen and carries the mark that says it is no program
#       running full screen. For the names, palette.exe is a small window of buttons that print nothing - squares of
#       colour - each with a name Windows can be asked for: the real exe starts its helper, the helper asks Wine's
#       accessibility layer, and the names are to be on the marks and in the legend. Started with "deaf" it draws
#       itself and then answers nothing more: the helper that asks it is to be stopped, its things are to keep their
#       numbers, and the things of a palette that does answer are to have their names all the same. And started with
#       "mute" its buttons have no name at all - only the label Windows puts up when the pointer rests on one - and
#       it writes down every press a button of its gets: with HOVER on, the real exe is to walk the real pointer over
#       them, read each label off the screen, press nothing, put the pointer back, let the pointer be while xdotool
#       holds a button of the mouse down, and let go of the mouse the moment xdotool's hand takes it. (witness.exe is
#       stopped for this: under Wine its hook keeps a program's own moves of the pointer from the screen.) Last,
#       mirror.exe shows the part of the screen with those windows again, at half its size and as it is at that
#       moment, the way a recording program's preview does: the real exe is to tell what stands in that picture from
#       the buttons it is a picture of, rest the pointer on four of them at the most, and then be done. And for the
#       halo, xdotool puts the real pointer in a corner of the real screen - each of the four in turn, and makes a
#       real click in one: the halo is to come up for each, go away for the same corner again and for that click.
#       The real exe is to make its three windows, set its ring down where the pointer is, take its keys from Wine as
#       it takes them from Windows - Return, pressed with the halo up, is to leave Notepad with as many lines as it
#       had - and give them back. Wine cannot leave a window out of pictures, so there the halo is what it is on an
#       old Windows: in the X server's picture, which is how the bench sees it, and reading nothing. Wine's table of
#       keys is slow to show a key that has already been handed over: 2 is made to begin a LOCK seven times
#       there, and is to be in none of them. Last, the four moves: SCOPE with the real pointer on a tool of the
#       palette, whose label lies against its inks; a routine locked with real clicks and named on the real
#       keyboard; a list put on the real clipboard by clip.exe, taken in and sent - the palette writes down what
#       was pressed, and Notepad has what was typed. SCOPE is left to finish four times in all: the first is to say
#       where it is, and to say on the real screen that it is done; by the second the list has put Notepad in front
#       of the buttons, with a caret blinking in it, and SCOPE is to say that it found nothing to name - soon, and
#       with the legend left as it was; for the third the buttons are in front again, and there is nothing new; and
#       the fourth, after CLEAR ALL on the page, is to go round every thing afresh, the caret blinking beside it.
#
# Neither is Windows. What only a real machine can say: how the hook sits with a real mouse driver, a touchpad, display
# scaling, an antivirus; how Chrome and the rest take the hands' wheel and middle click; and whether the camera there
# can follow a page that Chrome scrolls on a 4K screen - a recording says so itself: a turn it followed has a px.
# And for the overlay: whether the screenshots a given program takes have it in them (one that photographs a single
# window, not the screen, will not); how long Windows takes to show a change to it; what stands above it - the Start
# menu, for one; whether the taskbar keeps its place while it is up; and how its numbers read once such a program has
# shrunk the picture. And for the names: what a current Windows says of the programs that matter - Paint and the other
# programs built the new way, a browser's page, an Office ribbon. Wine answers only for plain Windows controls, and
# through the older of Windows' two ways of asking; on a real Windows that older way is answered for the newer
# programs too, but nothing here can say how well. And for HOVER: what the labels of real programs look like to the
# reader - Wine's own label print is too small for it, so the palette sets the size a real Windows uses - how long
# they take to come up, and what else a resting pointer sets off there. And for the halo: that Windows does leave its
# three windows out of every picture of the screen, this program's own camera's first of all; how it looks where each
# pixel is as solid as it says, which Wine without a compositor cannot show; how closely it keeps up with a mouse
# moved fast; and what stands above it.
#
# And one thing Wine itself gets wrong, which the bench has to live with. In a virtual desktop Wine 9.0 keeps what it
# knows of the screen behind two locks, and takes them in one order when a program selects a bitmap to draw in - the
# camera does, for every picture - and in the other when a program reads that knowledge afresh because another program
# has just started - asking where the pointer is does that. Two threads of one program can then wait on each other for
# good: HUELLA's camera and its keeper are two such threads, and probe.exe starting is such a start. It is rare. When
# the Wine half fails and the exe is found that way - two of its threads waiting on one lock of Wine's own, and still
# there three seconds on - that run says nothing about HUELLA, and it is made again, three times at most. (This is
# looked for where Linux numbers its calls as x86-64 does; elsewhere such a run simply fails.) Windows has no such locks.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
SRC="$(cd "${1:?usage: run.sh <folder with the source> [sim|wine|all]}" && pwd)"
WHAT="${2:-all}"
export HUELLA_WORK="${HUELLA_WORK:-$HERE/work}"
mkdir -p "$HUELLA_WORK"
export PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN="${HUELLA_GO:-go1.24.7}" GOFLAGS=-mod=mod

(cd "$SRC" && test -z "$(gofmt -l .)" && go vet . && GOOS=windows GOARCH=amd64 go vet . \
  && go build -buildvcs=false -o "$HUELLA_WORK/huella-sim" . \
  && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o "$HUELLA_WORK/huella.exe" .)
echo "built: $(sha256sum "$HUELLA_WORK/huella.exe" | cut -c1-16)  huella.exe"

rc=0
if [ "$WHAT" != wine ]; then node "$HERE/sim-test.js" || rc=1; node "$HERE/scroll-test.js" || rc=1; node "$HERE/overlay-test.js" || rc=1; node "$HERE/halo-test.js" || rc=1; node "$HERE/kit-test.js" || rc=1; fi

# Is the real exe waiting on itself inside Wine? Two of its threads on one and the same lock of Wine's own (202 is the
# call a thread waits for a lock in), and still there a moment later.
waiting() { for t in /proc/"$1"/task/*; do awk '$1 == 202 { print $2 }' "$t/syscall" 2>/dev/null || true; done | sort | uniq -d; }
stuck() {
  local pid a b
  pid="$(pgrep -x -f 'huella\.exe' | head -1 || true)"
  [ -n "$pid" ] || return 1
  a="$(waiting "$pid")"
  [ -n "$a" ] || return 1
  sleep 3
  b="$(waiting "$pid")"
  [ -n "$b" ] && [ "$a" = "$b" ]
}

# The Wine half, once: a screen, a Wine of its own, Notepad, the witness and the exe; the test; and all of it taken
# down again. VOID says whether a run that failed found the exe stuck inside Wine.
wine_half() {
  local r=0
  VOID=0
  pkill -f "Xvfb :98" 2>/dev/null || true
  Xvfb :98 -screen 0 1280x800x24 -nolisten tcp >/dev/null 2>&1 &
  sleep 1
  wineserver -k 2>/dev/null || true
  rm -rf "$WINEPREFIX"
  wine wineboot -i >/dev/null 2>&1
  # One virtual desktop for every Wine program, so that they all share one mouse and one keyboard. Wine's server has to
  # be down for the setting to take.
  wine reg add 'HKCU\Software\Wine\Explorer' /v Desktop /d Default /f >/dev/null 2>&1
  wine reg add 'HKCU\Software\Wine\Explorer\Desktops' /v Default /d 1280x800 /f >/dev/null 2>&1
  wineserver -k 2>/dev/null || true
  sleep 1
  cd "$HUELLA_WORK"
  # three hundred lines, no two alike anywhere along them: a page whose every line reads the same under the cursor
  # gives the camera nothing to tell one line from the next by
  python3 -c "
import random
random.seed(11)
w='inverter relay breaker feeder busbar transformer switchgear controller battery string combiner tracker module rectifier contactor fuse disconnect meter recloser capacitor reactor'.split()
open('long.txt','w',newline='\r\n').write('\n'.join('Line %03d: ' % i + ' '.join(random.choice(w) for _ in range(11)) for i in range(1,301))+'\n')"
  rm -f witness.log probe.txt huella-macro.json huella-kit.json
  setsid nohup wine notepad long.txt >/dev/null 2>&1 &
  sleep 6
  setsid nohup wine witness.exe witness.log >/dev/null 2>&1 &
  setsid nohup wine huella.exe > huella.log 2>&1 &
  sleep 5
  timeout 30 wine probe.exe probe.txt place >/dev/null 2>&1   # Notepad over most of the screen, and in front
  node "$HERE/wine-test.js" || r=1
  if [ $r != 0 ] && stuck; then VOID=1; fi
  wineserver -k 2>/dev/null || true
  pkill -f "Xvfb :98" 2>/dev/null || true
  return $r
}

if [ "$WHAT" != sim ]; then
  (cd "$HERE/wintools" && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$HUELLA_WORK/witness.exe" ./witness \
    && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$HUELLA_WORK/probe.exe" ./probe \
    && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$HUELLA_WORK/palette.exe" ./palette \
    && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$HUELLA_WORK/mirror.exe" ./mirror \
    && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o "$HUELLA_WORK/clip.exe" ./clip)
  export DISPLAY=:98 WINEPREFIX="$HUELLA_WORK/prefix" WINEARCH=win64 WINEDEBUG=-all HUELLA_NO_BROWSER=1
  unset TMPDIR                                   # with TMPDIR set, Wine stops as it starts
  for try in 1 2 3; do
    r=0
    wine_half || r=$?
    if [ $r = 0 ]; then break; fi
    if [ "$VOID" != 1 ] || [ $try = 3 ]; then rc=1; break; fi
    echo
    echo "Wine has deadlocked the program inside Wine's own display code (see the top of run.sh): that run says nothing about HUELLA. Once more."
    echo
  done
fi
exit $rc

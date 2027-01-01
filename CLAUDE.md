# HUELLA: notes for Claude

A macro recorder for Windows. One exe, Go standard library only, with a local page that reads
the screen. `MANUAL.md` describes all of it. `huella-notes-r1.md` says how it came about and
how its owner works. Read both before changing anything.

## How the work goes

- A rev starts as a brief from the owner. Claude writes it; the owner runs the exe on a real
  Windows machine and gives the verdict. The bench is how Claude checks a rev before that.
- Every rev gets a new file name, `huella-rNN.exe`, at the root. Numbers jump when the owner
  says so: r11 was followed by r20, and the one after r30 is r50. The revs between do not
  exist.
- What has shipped stays as it is: the exes, the zips, the pictures and the GIFs.
- `README.md` is the owner's quick start, in the owner's words. `MANUAL.md` is where a rev is
  written up.

## Where things are

One package, at the root. Each file says at its top what it is for.

    main.go                the program: the camera, the ears, the hands, the recorder, the run,
                           and the server the page talks to
    kit.go                 the four moves - SCOPE, LOCK, LOAD, SEND - and the block a chat is given
    halo.go                the halo: the ring round the pointer, and its keys
    hover.go               HOVER: the pointer walked over what has no name
    overlay.go             the overlay: boxes and numbers drawn on the screen itself
    legend.go              the legend: one table of every thing that has a name
    names.go               what the software calls its things; names_windows.go asks Windows
    scroll.go              how far a page went for a turn of the wheel
    type.go                the type the program prints in, pixel by pixel
    plat_windows.go        Windows itself: user32 and gdi32 called directly, no CGo
    plat_sim.go            the stand-in for Windows, which is what builds anywhere else
    huella.js              the page's side; the program adds it to LINCE as it serves the page
    cadena-lince-r3.html   LINCE, the reader, included as is. It is not edited.
    bench/                 the test bench

## Build

    GOTOOLCHAIN=go1.24.7 CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -o huella-rNN.exe .

A release is built with Go 1.24.7 and exactly this line, and the build is reproducible: r30's
source gives `huella-r30.exe` byte for byte (sha256 `b209dcc06349bdae…`). A change to any
source file, a comment included, changes the exe. So r30's source is left alone until a new
rev changes it, and the headers of `main.go` and `huella.js` still say r21 for that reason.

The stand-in is the same source built for Linux: `go build -o huella-sim .`, then
`HUELLA_PORT=9291 HUELLA_NO_BROWSER=1 ./huella-sim`. `HUELLA_SIM=some.png` is the screen it
shows; without one the screen is 640x360 and empty. The suites draw theirs in the browser
(`bench/screens.js`), and work it through `/sim/…`, which only the stand-in answers.

## Test

    cd bench
    ./run.sh .. sim      # the page against the stand-in: 599 checks, about 22 minutes
    ./run.sh .. wine     # the real exe under Wine: 143 checks, about 12 minutes

- `run.sh` builds with the release Go and prints the head of the exe's checksum.
  `HUELLA_GO=local` takes the machine's own Go.
- A fresh cloud machine has no Wine and no xdotool:
  `apt-get update && apt-get install -y --no-install-recommends wine wine64 xdotool`.
  Chrome, Node with Playwright, Xvfb and ImageMagick were there already (December 2026).
- The checks have clocks in them. Run one half at a time, on a machine doing nothing else.
- One suite alone, once `run.sh` has built into `bench/work/`: `node kit-test.js`, from
  `bench/`. `bench/work/` is not kept by git, and a Wine run leaves 700 MB in it.
- Known wobble: in `kit-test.js`, "it finds its own plate in its camera's picture…" failed in
  one run of four on r30: one look of 141 found something of the halo still up. Run the suite
  again before reading anything into it.
- Neither half is Windows. The top of `run.sh` lists what only a real machine can say.

r30 as it stands here passed all of it at the turn of 2027, built with the release Go: the
Wine half on a build that is `huella-r30.exe` byte for byte. When r30 was built, only part of
the kit suite had been run.

## With each rev

- `rev` in `main.go`: the page and the block take it from there. And the headers of `main.go`
  and `huella.js`.
- The checks that name the rev, and the suites' own headers: `grep -n "r30" bench/*.js`.
- `MANUAL.md`: the status at its top, "Limits in rNN", the build line and the checksum.
- This file, where it names a rev, a count or a checksum.
- For `README.md`, say what would change (the exe it names, its status line) and let the
  owner decide.

## Ground rules of the program

- Standard library only. No installer, no account, no API key.
- Nothing leaves the machine. It listens on 127.0.0.1 only, and the page loads nothing from
  outside.
- No model in the loop. A chat is given a block of text and gives a list back; it never sees
  the screen.
- The mouse and the keyboard belong to the program in front. HUELLA takes for itself only what
  the manual says it takes: the halo's keys while the halo is up, and F1 to F11 while a
  recording or a run is on. Esc it only hears: it stops a run, and SCOPE.
- The hands press nothing unless a run is on. HOVER and SCOPE move the pointer and no more.
- A wrong number is worse than no number. Where it cannot tell, it says so.
- Comments and documents are in plain words, in the voice the code already has: the camera,
  the ears, the hands. Keep to it.
- The licence is the Unlicense, `LICENSE.txt`. The MIT file of earlier revs was taken out on
  purpose.

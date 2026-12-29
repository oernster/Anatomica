# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `TestTheWordsAreClean` in `internal/infrastructure/sources`; `cmd/packanatomica` against the sources themselves |
| I-11 | A structure without words, a picture nobody dated, a person without a portrait: each is said or left out, never filled in | the tests of `internal/infrastructure/packed` |
| I-12 | The laboratory's formulas agree with values worked out apart from the app | the tests of `internal/domain/laboratory` |
| I-13 | What stands behind the reader's choice is neither read nor drawn before it is asked for | `TestThePageOfEveryThing` in `internal/ui/app` |
| I-14 | No frame for a picture stands empty | the same test, by `testkit/atlaskit` in the shared module |
| I-15 | No sentence tells of anybody's health, no figure is a normal range | `TestNothingTellsOfAnybodysHealth` in `internal/infrastructure/packed` |

## 2. Layers

```
internal/domain/
  things                    the kinds of thing with a page and how one names another
  body                      the structures and how they differ, the systems, the regions, the views of
                            the models and what a quiz may ask for
  tissues                   the tissues, cells, cell parts and molecules with their micrographs
  processes                 how the body works, by group
  history                   the moments, the people and the plates
  seeing                    the ways of seeing inside and the words of anatomists
  laboratory                the experiments as formulas, with the limits of each setting
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared desk; files for each subject
internal/infrastructure/
  packed                    the data, photographs and views built in and the reading of them
  sources                   what is quoted of each source and the credits
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the app's own pages, on the shared painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/anatomica              the composition root
cmd/packanatomica          holds the data to its published sources; makes the photographs and measures
                            what a quiz may ask for
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists stand in `packed/data`. `cmd/packanatomica` holds every sentence in them to its source,
at the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is
built in once, at its start; `packed.Load` refuses data that points at something Anatomica does not
hold.

`quiz.json` is the one list no hand keeps. The same command measures, in the pictures of the models as
large as each layout shows them, which structures have room for a finger; a test measures again and
compares. The question showing stands in the Desk beside the page and never in it, so nothing of a
quiz can reach what is kept. Which one comes next is picked by a function handed in at the start.

### 3.2 A subject

The front page has eight. Body, Tissues, Processes, Timeline, People and Plates have files of their
own name in every layer. Systems has two sets, `systems` and `structure`; Laboratory has
`laboratory` and `seeing`. What joins them is `application/desk.go`, `application/page.go`,
`application/see.go` (the ways from one subject into another), `layout/layout.go`, `paint/acts.go`,
`paint/front.go` and `app/app.go`.

### 3.3 A picture of a body model

The models themselves are not in the app. Each view is two files in `packed/data/views`: a grey
picture with its lines, then a map of the same size whose number at each point says which part
stands there. `views.json` names the parts by number, with the structures each belongs to and the
hue it may take. `paint/models.go` colours the named parts, keeps the lines and answers which part a
tap means: the one under it, else the nearest named one within reach.

### 3.4 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.5 What is kept

| File | Holds |
|---|---|
| `~/.config/anatomica/state.json` | the bookmarks, the order of the notes, the pens of the notes as they were last left |
| `~/.config/anatomica/choices.json` | whether everything kept apart may be shown; whether the first notice was read |
| `~/.config/anatomica/notes/` | one file for each thing written about |
| `~/.cache/anatomica/articles/` | one file an article, with an index |
| `~/.cache/anatomica/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and which structure has its turn on it |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every such app has: bookmarks, notes, moves, the head and foot of a page, the lists, the line of time, the choices, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an app under test, the guards |
| `infrastructure/packing`, `ui/album` | reading what is built in; the pictures at the sizes they are drawn |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared one | a copy of it | one fix reaches every app |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| The body models | pictures drawn beforehand, each with a map of its parts | the models themselves | the tablet has no way to turn a model fast enough; a map still answers a tap |
| The colour of a part | laid on as the page is drawn | a picture for each choice | one view serves every structure in it |
| What is kept apart | decided in `application/apart.go`; every painter asks it | each page deciding | one rule cannot differ between a list and a page |
| A subject with neither photograph nor view | the words take the room | an empty frame | a frame promises a picture |
| Where two sources differ | the fact is left out and the difference named | one of the two | nobody qualified has settled it |
| The Latin names | left out | shown | the user's ruling |
| The counts on the front page | counted from the data | written down | the data change |
| The laboratory's starting values | set as the desk opens | zeros in a new bookmark | a tube of no width has no answer |

What each of these choices gains and costs, with those about the subject itself, is in
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.

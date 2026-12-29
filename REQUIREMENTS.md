# Anatomica: Requirements

Written on 2026-12-26 from the user's plan of the same day. The drawings were approved on 2026-12-27. Nobody
qualified in anatomy has read the content yet: see Q-1.

## 1. Introduction

### 1.1 Purpose

A portrait of the human body, from the skeleton to the molecule, for the reMarkable Paper Pro. It
lets the reader take the body apart in layers, go from a system to an organ, to its tissue, its cells
and their parts, read how each works, see how pictures of the living body are made and follow how
people came to know it; a small laboratory lets the reader work the figures. Each statement says who
makes it. Everything but the full articles is built in, so it needs no network. It is for learning and
not for medicine.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All are in scope.** Each phase ends in a release; work on the next one starts
after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | The body in layers, Systems, Tissues and cells, How it works with the senses, Timeline, People, Plates, Laboratory (tube, lever, lens, diffusion, what a scanner measures) with the ways of seeing, handwritten notes, a structure of the day |
| 2 | 1.1.0 | Laboratory: stretch of a rod, heat passed on, binding curve, pressure and volume in a pump; how one body differs from another |
| 3 | 1.2.0 | Laboratory: osmosis, membrane potential; a quiz on the names, if the reader wants one |

Won't this time:

- Newer data by download: newer data comes with a new version of the app.
- A list of what was read lately: Bookmarks serve that.
- Turning a model by finger: every picture is worked out on a computer beforehand.
- Development from the first cell to birth as a subject of its own: single processes tell of it.
- Links to InkEpoch, InkMatter or WildFolio: none of them has to be there.

Out of scope (decided, not deferred):

- Telling what is wrong with anybody: no signs of illness, no diagnosis, no sorting of cases.
- Advice on health, diet, exercise, medicines, doses or first aid.
- A normal range, a threshold or any figure a reader could hold a measurement of their own against.
- Any question about the reader's own body.
- How to operate, dissect or examine.
- A figure for a real vessel, joint, eye or cell worked out from an ideal tube, lever, lens or sheet.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Model (a picture worked out from a model of a body), Microscope (a photograph through one), Old plate (a drawing or photograph out of the history), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Structure | One named part of the body, from an organ system's bone or vessel down to a gland in the skin |
| Teaching models | BodyParts3D 4.0, the first of the two bodies the pictures come from: scanned teaching models, artists' work and one scanned heart |
| Visible Human | The second: one man, photographed slice by slice after his death; here through the Voxel-Man labels and the Human Reference Atlas |
| Layer | Bones, muscles, vessels, organs or the brain with its nerves, shown apart |
| System | One of eleven groups the sources use, such as the digestive system |
| Eye and ear | A twelfth group; it is the app's own and is called that |
| Region | One of seven parts of the body, such as the thorax |
| Tissue, cell, cell part, molecule | The smaller steps of the scale, each with words of its own |
| Process | Something the body does, such as the heartbeat |
| Moment | One dated event in the history of knowing the body |
| Plate | One old drawing, print or photograph of the body |
| Kept apart | Shown only once the reader has chosen to see such things (FR-011) |
| Left, right | Those of the body shown, never of the reader's page |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- BodyParts3D 4.0: <https://dbarchive.biosciencedbc.jp/en/bodyparts3d/desc.html>
- Human Reference Atlas 1.10: <https://humanatlas.io>
- Uberon v2026-11-05, Cell Ontology v2026-12-22, Foundational Model of Anatomy 5.1.0
- J. H. Hubbell, NSRDS-NBS 29, 1969 (how X-rays are weakened)
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- Scribarium: REQUIREMENTS.md, the nearest app in shape
- InkMatter: REQUIREMENTS.md (figures worked by the app)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside Chronarium, CurioVault, InkBoard, InkCosmos, InkEpoch, InkFromage,
InkGem, InkMatter, Inkquirer, Scribarium and WildFolio, sharing their code through the
`reMarkablePro-common` module.

### 2.2 User classes

One: the reader. No reader is taken for a patient or for a student of medicine.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn. The marker's own device gives position, pressure and tilt, as WildFolio's
notebook reads them.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| Uberon, the Foundational Model of Anatomy, the Human Reference Atlas's tables | Names, systems, regions and what belongs to what | 394 structures in the systems and 5 in none. 45 stand in two systems or more; six have no system two sources agree on; 68 have no region |
| The same | "Part of" said by both Uberon and the Foundational Model | 149 pairs on 132 structures. What one source alone says is left out |
| Wikipedia at fixed revisions | Words | 3,370 sentences on 399 structures, 104 processes, 78 cells, 40 tissues, 29 cell parts, 23 systems, 16 molecules and 129 terms |
| Wikipedia's boxes of facts | Origin, insertion, action, nerve, artery and the like | 806 facts on 288 structures. 39 disagree with the names' sources: see FR-033 |
| BodyParts3D 4.0 | The teaching models | 2,234 parts. 201 of the 394 structures are joined to them by the same identifier; for the others the join is not made or there is no part |
| Voxel-Man, the Human Reference Atlas | The Visible Human | The trunk in 202 named objects; 918 shapes of the male body |
| Wikipedia | Moments and people | 89 moments, 60 of them in Europe; 48 people, 39 with a portrait of which 10 are imagined |
| Wikimedia Commons | Old plates | 40; nine carry a source's word that the plate, its book or its idea was wrong |
| Wikimedia Commons | Photographs through the microscope | 109; the pages of 46 do not say whose tissue it is, those of 9 name no more than a mammal; 27 have a scale bar |
| US National Institutes of Health, US Food and Drug Administration | How pictures of the body are made | 28 sentences on 6 ways of seeing |
| Open papers and books, the National Bureau of Standards | The formulas of the laboratory | 11 experiments, 67 worked cases |

The counts are those of the research. What the app ships is counted again when its data are made.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "Anatomica";
  its folder is `/home/root/xovi/exthome/appload/anatomica`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. A command run by the maintainer holds it to
  its sources, a sentence to its article's revision or its page and a photograph to its SHA-256.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Grey models with dark outlines read well on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | A finger finds a rib or a small vessel in a picture; where it does not, the list beside it serves | The user, on the tablet | The first build shown on the tablet |
| A-3 | The models may be shown as teaching pictures although their makers warn of errors | Whoever reviews them (Q-1); until then the app says that nobody qualified has | Whenever a reviewer is found |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
Anatomica shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows eight tiles.

**FR-002 Label of a page** (Must, phase 1)
Anatomica shall show on every subject's page the word Sources, Model, Microscope, Old plate, Worked out or Schematic
for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
Anatomica shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph or a plate also names its maker, for the small ones of a list on the page that
each opens; a model names which of the two bodies it is.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, Anatomica shall show the subject's
sources, their versions and licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then Anatomica shall write "not known" in its place.
Acceptance: a micrograph whose page names no stain shows "not known".

**FR-006 Bookmarks** (Must, phase 1)
Anatomica shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then Anatomica shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, Anatomica shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the
structure, the layer, the side, the choices, the settings of an experiment and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When Anatomica starts, it shall show the front page. When the reader taps a subject's tile,
Anatomica shall show the page that subject opens on. Until it is closed, the layer and
side last looked at, the choices made and the settings of each experiment stay as they were left.
Acceptance: set the tube to 0.4 mm, go to the front page, open the tube: it is still 0.4.

**FR-010 Corner menu** (Must, phase 1)
Anatomica shall offer in the shared corner menu: About these figures, About, Licence, Close
Anatomica and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Things kept apart** (Must, phase 1)
Until the reader has chosen to see such things, Anatomica shall show in the place of a picture or a
moment marked as sensitive its name, what sort of thing it is and one button, "Show it". Marked are
human remains, bodies taken without leave, executions and birth: 22 moments, 11 plates and 5
photographs through the microscope. A drawn skeleton or muscle is not marked.
Acceptance: a test finds that no marked picture is drawn anywhere, tiles and lists included, before
the choice.

**FR-012 The choice can be taken back** (Must, phase 1)
When the reader has chosen "Show it", Anatomica shall ask whether this one or all such things are to be
shown; it shall offer "Keep them apart again" under About these figures.
Acceptance: the choice for all is there after a restart; taking it back hides them again.

**FR-013 Not for medicine** (Must, phase 1)
Anatomica shall say under About and on the first start that it is for learning, that it tells nothing of
anybody's health and that a doctor is the one to ask. It shall show no sentence that tells of illness, a
treatment, a dose or a normal range.
Acceptance: a test finds none of a list of such words in what is shown except where a person has read
the sentence and let it stand; the words stand on both pages.

**FR-014 Words shown** (Must, phase 1)
Anatomica shall describe each structure, system, tissue, cell, cell part, molecule, process, person, moment
and plate with whole sentences of its source, unchanged, taken from a revision or a page that is recorded. A sentence that
leans on the one before it is shown only with it.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-015 Read about it** (Must, phase 1)
When the reader taps "Read about it", Anatomica shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures. A page with
no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-016 Article that cannot be had** (Must, phase 1; the failure path of FR-015)
If an article is not kept and cannot be fetched, then Anatomica shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-017 Find** (Must, phase 1)
When the reader enters letters on the shared keys, Anatomica shall list the structures,
systems, tissues, cells, processes, terms, people, moments and plates that match: a word of the name starting
with them or of another English name it goes by. Accents count for nothing.
Acceptance: "thigh" lists the femur; "rontg" lists Röntgen.

**FR-018 Nothing found** (Must, phase 1; the failure path of FR-017)
If nothing matches, then Anatomica shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-019 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one structure, system, tissue, cell, process, person,
moment or plate, Anatomica shall open the shared notebook for it; everything written is listed from
Bookmarks. A page about no one of them offers no Notes.
Acceptance: a note on the heart is there after a restart; the list of structures has no Notes.

**FR-020 Ink that cannot be saved** (Must, phase 1; the failure path of FR-019)
If a note cannot be saved, then Anatomica shall say so on the notebook's page and keep the ink
on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-021 Words in English** (Must, phase 1)
Anatomica shall show everything in English but proper names and what stands on an old plate itself. If Wikimedia's record of a drawing
in an article says that its words are in another language, then Anatomica shall leave it out.
Acceptance: no figure's words are in another language.

**FR-022 Structure of the day** (Must, phase 1)
Anatomica shall show on the front page one structure that has a picture of a model and at least two
sentences; none of those marked under FR-011 and none of the reproductive system. It shall be the same
one all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same structure on every start; none comes twice before each has
come once.

### 3.2 Phase 1: The body

**FR-025 The body in layers** (Must)
Anatomica shall open the Body on one whole figure and let the reader choose the layer (bones, muscles,
vessels, organs, brain and nerves) and the side seen (front or back); it shall write beside the figure
the names of the largest parts seen, each joined to its part by a line. A tap on a name opens it.
Acceptance: each of the five layers is drawn from the front and from the back.

**FR-026 Touching a part** (Must)
When the reader touches a part of the figure, Anatomica shall fill it with one flat colour, write its
name and offer its page.
Acceptance: a touch on the left femur in the layer of bones names the femur.

**FR-027 Touching nothing** (Must; the failure path of FR-026)
If the reader touches the figure where no named part is, then Anatomica shall choose the nearest named
part within 30 pixels; with none there it shall leave the page as it is.
Acceptance: a test touches the white beside a rib and the white far from any part.

**FR-028 The same by list** (Must)
Anatomica shall offer for every figure a list of the structures it holds, so that all of them are
reached without touching the picture.
Acceptance: a test opens every structure of a layer from its list.

**FR-029 Which way round** (Must)
Anatomica shall write on every picture of a model from which side it is seen and mark which side of the
picture is the body's right and which its left.
Acceptance: a test finds the liver on the side marked right in every picture that holds it.

**FR-030 One body at a time** (Must)
Anatomica shall name on every picture of a model which of the two bodies it comes from; it shall never
lay a part of one over a part of the other.
Acceptance: a test finds one body in the record of every picture.

**FR-031 What the models lack** (Must; the failure path of FR-025)
If neither model holds a structure, then Anatomica shall write "not in the models" where its picture
would stand. A grey picture of the whole it is part of, else of the region it lies in, may stand there under
words that say so; a reproductive organ that neither model holds has none. It shall say on the layer of the brain that most
nerves are missing and on the lymphatic system that its vessels and nodes are.
Acceptance: the vagus nerve's page shows the words.

**FR-032 Where the bodies come from** (Must)
Anatomica shall have a page on the origin of both bodies, one tap from every picture of a model. It shall
say of the teaching models that they were made in Japan from scanned teaching models of plastic, clinical
scans and artists' work after textbooks; that the heart comes from a scan and many parts are one side
mirrored; that their makers warn of many errors. It shall say of the Visible Human that he was a man who
had been executed and lead to that moment, which FR-011 keeps apart.
Acceptance: inspection of the golden images; a test follows the way from every such picture.

**FR-033 Where the sources differ** (Must)
If two sources disagree on a fact about a structure, then Anatomica shall show both (each with its
source) or leave the fact out; it shall never choose one in silence.
Acceptance: a test finds for each of the 39 known disagreements either both or none; the biceps
brachii shows no nerve roots, on which its sources differ.

**FR-034 No one body stands for all** (Must)
Anatomica shall say on the page of FR-032 and under About these figures that bodies differ in size,
shape and in where vessels run; that each model is one body or one set of teaching models.
Acceptance: inspection of the golden images.

### 3.3 Phase 1: Systems and structures

**FR-035 The systems** (Must)
Anatomica shall list the eleven systems and the group of eye and ear, each with a picture of a model or a
photograph through the microscope and its number of structures; it shall say that a structure may stand
in several. The group of eye and ear carries the words "a group of our own".
Acceptance: the numbers equal those a test counts in the data.

**FR-036 One system** (Must)
Anatomica shall show a system's words, its picture, its structures and the processes joined to it, each
of which a tap opens.
Acceptance: the cardiovascular system leads to the heart and to the heartbeat.

**FR-037 In no system** (Must)
Anatomica shall list apart the structures no two sources place in a system: the five that none places
(peritoneum, greater omentum, mesentery, breast, Broca's area) and those whose sources disagree.
Acceptance: each of them is reached from that list.

**FR-038 One region** (Must)
Anatomica shall show for each of the seven regions its layers (one behind the other) and its structures;
where the Visible Human holds the region its layers come from there.
Acceptance: the thorax shows ribs, lungs and heart as three layers.

**FR-039 Choosing** (Must)
When the reader chooses systems, regions or "with a picture", Anatomica shall list the structures that fit
all the headings chosen; within one heading any of the choices will do.
Acceptance: Muscular with Upper limb gives the number a test counts.

**FR-040 None fits** (Must; the failure path of FR-039)
If no structure fits the choices, then Anatomica shall say so and keep the choices.
Acceptance: Urinary with Upper limb shows the words.

**FR-041 One structure** (Must)
Anatomica shall show a structure's picture, words, systems, region, what it is part of and the facts its
article gives, such as artery, vein and nerve. It leads to its parts, tissues, processes, moments and
plates, each of which a tap opens.
Acceptance: the heart leads to its left ventricle, to cardiac muscle and to the heartbeat.

**FR-042 A muscle or a joint** (Must)
Anatomica shall show for a muscle its origin, insertion, action, nerve and artery, for a bone the bones it
meets, wherever a source gives them. Its picture shows the muscle in colour with the bones it lies on.
Acceptance: the biceps brachii shows two origins.

**FR-043 The inside** (Must)
Where a model holds the inside of a structure, Anatomica shall show it cut open, each part numbered and
named; a cut face is told apart from an outer one.
Acceptance: the heart cut open names its four chambers.

**FR-044 Side by side** (Should)
When the reader taps Compare on a structure's page, Anatomica shall show it beside one or two others of
the same system at one scale, which is drawn as a bar.
Acceptance: the femur, tibia and humerus stand at one scale.

**FR-045 Sizes are those of a model** (Must)
Anatomica shall write beside every scale bar on a model that the size is the model's and nobody's own.
Acceptance: inspection of the golden images.

**FR-046 The reproductive system** (Must)
Anatomica shall show the reproductive system as it shows every other one, in the words of its sources and
in medical drawings or photographs through the microscope. It shall show no photograph of a person's
body and no whole figure with its skin.
Acceptance: a person looks at every picture of the system before release.

### 3.4 Phase 1: Tissues and cells

**FR-050 The scale** (Must)
Anatomica shall show the way from the body to the molecule in seven steps (body, system, organ, tissue,
cell, cell part, molecule), one example to each; a tap on a step opens it. From there the four lists, the
photographs and what is kept apart are reached.
Acceptance: each step of the example is joined to the next by a sentence of a source.

**FR-051 The tissues, cells, cell parts and molecules** (Must)
Anatomica shall list the four kinds apart, the cells in groups by where they work.
Acceptance: 40 tissues, 78 cells, 29 cell parts and 16 molecules are each in the lists once.

**FR-052 One tissue or cell** (Must)
Anatomica shall show its words, a photograph through the microscope where a free one is held and the
structures it is found in.
Acceptance: the red blood cell shows the smear of blood.

**FR-053 What a photograph shows** (Must)
Anatomica shall write beside every photograph through the microscope what it shows, whose tissue it is as
its page says, the stain and the sort of microscope; it shall say that the colours are those of the
stain. A picture known to be of another animal is never shown.
Acceptance: a test finds "the source does not say whose" on each of the 46 whose pages do not say.

**FR-054 How large it is** (Must)
Anatomica shall draw a scale bar where the picture has one or its page gives the width that its
magnification holds for; it shall never print a magnification.
Acceptance: a test works the bar's length out again from the width on the screen.

**FR-055 Size not known** (Must; the failure path of FR-054)
If a photograph has neither, then Anatomica shall write "size not known".
Acceptance: a test finds a bar or those words for every one.

**FR-056 No photograph** (Must; the failure path of FR-052)
If no free photograph of a tissue or a cell is held, then Anatomica shall write "no photograph".
Acceptance: a test finds a licensed photograph or those words for every one.

**FR-057 HeLa and Henrietta Lacks** (Must)
Anatomica shall show the photograph of HeLa cells only on a page that also tells of Henrietta Lacks and
that her cells were taken without her leave.
Acceptance: a test finds the picture on no other page.

### 3.5 Phase 1: How it works

**FR-060 The processes** (Must)
Anatomica shall list the processes in groups by what they do for the body; each stands in one group.
Acceptance: 104 processes are each in the list once.

**FR-061 One process** (Must)
Anatomica shall show a process's words in the order in which its source tells them and lead to its
structures and cells. A drawing made for it is labelled Schematic.
Acceptance: the heartbeat leads to the heart and to the cardiac muscle cell.

**FR-062 The senses** (Must)
Anatomica shall give the senses a page of their own that leads to the organ, the cell and the process of
each. It shall say that more than five are now recognised, in the words of the source.
Acceptance: seeing leads to the eye, the rod cell and visual perception.

### 3.6 Phase 1: Timeline

**FR-065 Through time** (Must)
Anatomica shall list the moments in order, each with its date as its source writes it, what sort of event
it is and the place where the source gives one; the reader may choose a part of the world or a sort of
event. The sorts are: published, observed, dissected, experiment, law, founded, named and prize given.
A moment whose only sentence Wikipedia's editors have marked is left out.
Acceptance: "the early part of the third century BC" stays as it is; a place no sentence gives is not shown.

**FR-066 Parts of the world side by side** (Must)
Anatomica shall draw above the list one line of time for each part of the world with a mark for each
moment. The scale of the line is written on it. It shall say that 60 of the 89 moments are in Europe
because of what was found in the sources and that the list is not the whole history. The dates showing stay when the
lines change. Marks with no room beside one another shall be drawn as one with their number.
Acceptance: a tap on a line chooses that part of the world; a test counts both numbers.

**FR-067 One moment** (Must)
Anatomica shall show a moment's date, place, sort, words and source; it leads to the structure, the people
and the plate it is about.
Acceptance: Harvey's book leads to Harvey, to the cardiovascular system and to the plate of the tied arm.

**FR-068 Dates that differ** (Must)
Where the sources do not settle the date of a moment, Anatomica shall say so beside its date; the words of the
moment tell what else is said.
Acceptance: a test finds the mark on the 8 moments the data mark so and what else is said in their words.

**FR-069 How bodies were come by** (Must)
Anatomica shall tell in the timeline of the laws, the bodies taken without leave and the people whose
remains were kept, under the names their sources give them; FR-011 keeps them apart until chosen.
Acceptance: the timeline holds the Murder Act, Sarah Baartman, the Anatomy Act and the Nuremberg Code.

### 3.7 Phase 1: People

**FR-070 The people** (Must)
Anatomica shall list the people in the order they lived. A person is held if a moment names them or a free
portrait of them is held.
Acceptance: 48 people are each in the list once; they come from 7 parts of the world.

**FR-071 One person** (Must)
Anatomica shall show a person's portrait where a free one is held, dates as printed and words; it leads to
the moments, plates and structures joined to them.
Acceptance: Vesalius leads to the plates of his book.

**FR-072 No portrait** (Must; the failure path of FR-071)
If no free portrait of a person is held, then Anatomica shall write "no portrait"; it shall draw
no likeness. A picture whose sitter or whose licence is in doubt counts as none. One made after
anyone could remember the person carries the words "imagined later"; ten do.
Acceptance: a test finds either a licensed portrait or those words for every person.

### 3.8 Phase 1: Plates

**FR-075 The plates** (Must)
Anatomica shall list the old plates in order of their year. Where the year was worked out for this app and
no source gives it, the plate says "year not known" and still stands in its place.
Acceptance: 40 plates are each in the list once.

**FR-076 One plate** (Must)
Anatomica shall show a plate whole with its maker, book, year, what it shows, its words and its licence;
the writing on it stays as it is. It leads to the person, the moment and the structure it shows.
Acceptance: the plate of the muscles leads to Vesalius.

**FR-077 Closer** (Should)
When the reader taps a part of a plate, Anatomica shall show that part as large as the copy held allows.
Acceptance: no part is drawn larger than its own pixels.

**FR-078 Now known to be wrong** (Must)
Where a source says that a plate, its book or the idea behind it was wrong, Anatomica shall show that
sentence with its source and say which of the three it speaks of. Where no source says so, it shall say
only that an old plate is no lesson in anatomy.
Acceptance: nine plates carry such a sentence; a test finds a source for each.

**FR-079 Another animal** (Must)
Where a plate shows an animal and not a person, Anatomica shall name the animal beside it.
Acceptance: Aselli's plate says dog; Malpighi's says frog.

### 3.9 Phase 1: Ways of seeing

**FR-080 Six ways** (Must)
Anatomica shall have a page on the ways of seeing inside a living body: X-ray, CT, MRI, ultrasound, PET with
SPECT and light with the microscope; each says what is sent in and what is measured, in its source's words.
The words of anatomists are listed from there, each under its sort.
Acceptance: each of the 29 sentences is on one of the six pages; each word is in the list once.

**FR-081 One way of seeing** (Must)
Anatomica shall show for each its words, a drawing labelled Schematic and what it shows badly where a source
says so; it shall say that the greys or colours of a picture are assigned and are not those of the body.
Acceptance: inspection of the golden images.

**FR-082 No finding** (Must)
Anatomica shall say nothing of what a picture means for a person, of who should have one taken or of a dose.
Acceptance: the test of FR-013 runs over these pages.

### 3.10 Phase 1: Laboratory

**FR-085 The experiments** (Must)
Anatomica shall list the experiments of that release, each with a small drawing and one line on
what it answers.
Acceptance: 1.0.0 shows five and beside them the chart of FR-096; 1.1.0 shows nine and 1.2.0 eleven.

**FR-086 Every experiment** (Must)
Anatomica shall show on every experiment its settings with their units, its result, a chart or a
drawing, its formula, what it takes for granted, its source and Reset; what it shows is labelled
Worked out.
Acceptance: Reset gives the settings of the first start.

**FR-087 Limits of a setting** (Must; the failure path of FR-086)
If a step would take a setting past its limit, then Anatomica shall leave it at the limit and
write the limit beside it.
Acceptance: a tube's radius never reaches 0.

**FR-088 A tube** (Must)
When the reader sets a tube's radius, its length, a viscosity and a pressure difference, Anatomica shall
show the flow, the resistance and the Reynolds number; it shall chart the flow against the radius and say
that the density is taken as 1,000 kg/m³.
Acceptance: 0.5 mm, 500 mm, 4 mPa·s and 1,000 Pa give 0.012272 mL/s and a Reynolds number of 3.9063; twice
the radius gives 16 times the flow.

**FR-089 Near the edge of the law** (Must)
If the Reynolds number is below 2,000 and the length divided by both the width and the Reynolds number is
from 0.3 up to 0.6, then Anatomica shall show the flow with the words "near the edge of the law".
Acceptance: 1 mm, 100 mm, 4 mPa·s and 1,000 Pa show 0.98175 mL/s with those words.

**FR-090 Where the law does not hold** (Must; the failure path of FR-088)
If the Reynolds number is 2,000 or more or that quotient is below 0.3, then Anatomica shall say that the law
does not hold and show no flow.
Acceptance: 1 mm, 100 mm, 1 mPa·s and 1,000 Pa show the words and no flow; a test on both sides of both edges.

**FR-091 A lever** (Must)
When the reader sets an arm, a force and an angle, Anatomica shall show the torque; when the reader also sets
the arm and the angle of a second force, it shall show how large that force is when the two balance.
Acceptance: 0.2 m, 10 N and 90 degrees give 2 N·m, which 40 N on an arm of 0.05 m balances; 0 and 180 degrees give 0 itself.

**FR-092 A thin lens** (Must)
When the reader sets a focal length and the distance of an object, Anatomica shall show where the image stands,
its size against the object's and three rays drawn to it.
Acceptance: 100 mm and 300 mm give 150 mm and half the size, upside down.

**FR-093 No image** (Must; the failure path of FR-092)
If the object stands at the focal length, then Anatomica shall say that the rays leave side by side and that
there is no image; if it stands nearer, it shall say that there is no real image.
Acceptance: 100 and 100 mm; 100 and 60 mm. The distances are compared as whole millimetres before anything
is divided.

**FR-094 Through a sheet** (Must)
When the reader sets a diffusion coefficient, two concentrations and a thickness, Anatomica shall show how much
passes through each square metre in a second and which way.
Acceptance: 2 × 10⁻⁹ m²/s, 1 and 0 mol/m³ and 100 µm give 2 × 10⁻⁵ mol/(m² s); equal sides give 0 itself.

**FR-095 What a scanner measures** (Must)
When the reader sets a thickness and how strongly a block weakens a beam, Anatomica shall show the share that
comes straight through; when the reader sets the time of an echo and the speed of sound, it shall show the depth.
Acceptance: 0.2 for each cm and 10 cm let 13.534% through; 100 µs at 1,540 m/s give 77 mm.

**FR-096 One material, many numbers** (Must)
Anatomica shall chart the Hounsfield number of one mixture like bone against the energy of the beam and write
that energy beside every such number; it shall give no number for a tissue.
Acceptance: the chart runs from 2,646 at 40 keV to 876 at 150 keV; it says that the density was chosen by us.

**FR-097 Not a body** (Must)
Anatomica shall say on every experiment that it is of an ideal tube, lever, lens, sheet, block, rod, plate, carrier,
pump or membrane and what it does not tell of a vessel, a joint, an eye, a cell, a bone, blood, a heart or a person.
Acceptance: inspection of the golden images.

### 3.11 Phases 2 and 3

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005, FR-013 to FR-021, FR-086, FR-087 and FR-097 hold for each.

**FR-100 Stretch, heat, binding and a pump** (Must, phase 2)
When the reader opens one of these four experiments, Anatomica shall work it from its published formula, say
where the formula fails and show no figure there. Each line of a chart with several is named beside it or
beside a piece of it.
Acceptance: the 16 worked cases of the four agree with the reference values as NFR-ACCURATE-002 asks; a
carrier with fewer than 20 or more than 80 of its 100 places taken shows no figure.

**FR-101 How bodies differ** (Must, phase 2)
Anatomica shall list how one body differs from another, by sort, in the words of its sources, each difference
joined to its structure, whose own page says it too; it shall call no body normal and none the usual one. Where
a sentence gives one share of people, a bar shows it.
Acceptance: 41 structures are listed under five sorts; a test finds no word that calls a body normal; each
share shown stands in its sentence.

**FR-102 Osmosis and membrane potential** (Must, phase 3)
When the reader opens either, Anatomica shall work it from its published formula and say that it tells nothing
of fluids given to people or of a living cell.
Acceptance: the 11 worked cases agree with the reference values; a concentration of 0 is refused.

**FR-103 A quiz** (Could, phase 3)
Where the reader asks for a quiz, Anatomica shall name a structure and let the reader touch it in a model; it
shall then show where it is with the words of its source. It asks for bones, for muscles, for the rest or
for all and only for a structure with room for a finger in both layouts: a square of 24 pixels lies whole
within a part of it. The page names nothing before the answer. It keeps no marks.
Acceptance: a test finds nothing written after the quiz; every one of the 110 structures is asked for,
answered and drawn in both layouts.

**FR-104 A touch that misses** (Could, phase 3; the failure path of FR-103)
If the reader touches another structure, then Anatomica shall name what was touched and show the one asked for.
Acceptance: a test touches a neighbour.

### 3.12 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | The command that holds the data to its sources, which stops at what they do not have |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with the reference values, worked out apart from the app in 60 digits, to 1 part in 10,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most five | A test over every value shown |
| NFR-GEOMETRY-001 | Every point of a picture of a model names the part that is drawn there; left and right are never swapped | A test over the map of every picture, with the liver, the spleen and the apex of the heart as witnesses |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs and old plates keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: parts carry numbers, lines differ in their dashes | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every structure, that its models are free of errors or that its moments
stand for the whole world. All three are said in About these figures.

### 3.13 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.14 Data requirements

- **Structures:** a stable name, other English names, identifiers in each source, systems, regions, what it
  is part of, words with their source, facts with theirs, pictures.
- **Tissues, cells, cell parts, molecules, processes, people, moments, plates, terms:** a stable name, words
  with their source, what each leads to. A moment also has its date as printed, a year to sort by that is
  never shown, its sort and its place where a source gives it.
- **Pictures of a model:** a grey picture with dark outlines, a map that gives the part at every point, the
  body it comes from, the side it is seen from and its scale. The colour of a chosen part is laid on by the app.
- **Photographs and plates:** each with its maker, its page, its licence and whether FR-011 keeps it apart;
  for the microscope also whose tissue, the stain and the width shown.
- **State kept on the tablet:** bookmarks, notes, the choice of FR-012 and articles. They stay until the
  reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| BodyParts3D 4.0 | CC BY 4.0; credit "BodyParts3D, © The Database Center for Life Science licensed under CC Attribution 4.0 International" | The teaching models |
| Voxel-Man Segmented Inner Organs of the Visible Human Male | CC BY | The trunk of the Visible Human |
| Human Reference Atlas 1.10 | CC BY 4.0 | Shapes of the Visible Human; its tables |
| Uberon v2026-11-05 | CC BY 3.0 | Names and relations |
| Foundational Model of Anatomy 5.1.0 | CC BY 4.0 | Names and relations |
| Cell Ontology v2026-12-22 | CC BY 4.0 | Names of cells |
| Wikipedia | CC BY-SA 4.0 | Sentences, facts and articles, each from a recorded revision |
| Wikidata | CC0 | Dates of people |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Portraits, plates, photographs through the microscope, each with its maker, its licence and links to both |
| US National Institutes of Health, US Food and Drug Administration | Public domain in the United States | Sentences on the ways of seeing |
| National Bureau of Standards, NSRDS-NBS 29 | Work of the United States, no notice of copyright in it | The weakening of X-rays |
| Papers, books and handbooks named in SOURCES.md | CC BY, CC BY-SA, CC0 or public domain | Formulas and their limits |

Left out: OpenStax, whose books are for non-commercial use only; the tables of the Federative International
Programme for Anatomical Terminology, which may not be passed on; NIST's web tables of X-ray weakening, all
rights reserved; the definitions of the ontologies, whose wording has mixed terms; a portrait of Rosalind
Franklin, for which no free licence could be proved. Latin names are left out until Q-2 is answered.

Anatomica is not connected with any of them. It is no medical device and claims no use as one.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Years are written
BC and AD but in a source's own words. Find ignores accents.

### 4.3 Risk

A reader may take a page for advice on their own body. FR-013, FR-082, FR-096 and FR-097 answer that: no
illness, no range, no figure for a person. The second risk is an error in a model or a name that nobody
qualified has seen; Q-1, FR-032 and FR-033 answer it. The third is harm done by showing the dead without
care; FR-011, FR-057 and FR-069 answer it. A wrong page harms nobody's treatment, so a full FMEA is
disproportionate.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Parchment, muted reds and blues | Pure colours on white, models in grey | Muted shades read as grey on this panel |
| Five destinations | Eight tiles on a front page with the structure of the day | As the other apps |
| Skin as the first layer | Bones, muscles, vessels, organs, brain and nerves; the skin is shown through the microscope | No whole figure with its skin (FR-046) |
| Four experiments first | Five in 1.0.0: imaging is worked too | The ways of seeing need it |
| The plan's own example of a tube | 0.5 mm and 500 mm | The plan's stands at the edge of the law; with its radius doubled the law fails |
| Original explanations | Sentences of the sources, unchanged | No text written by AI |
| Latin names | Left out for now | Q-2 |
| Magnification of a photograph | A scale bar or "size not known" | A magnification is true for one width only |
| 25 to 40 moments | 89, 22 of them kept apart | The sources gave them |
| Reading history | Not kept | Bookmarks serve that |
| Quiz | Without marks | Optional in the plan |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-1 | Who that is qualified in anatomy will read the names, the pictures joined to them and the words? | Nobody is named. Ruled on 2026-12-27: 1.0.0 may be released without, with the app saying that nobody qualified has read it | Open for as long as that is so |
| Q-2 | May the 239 Latin names, which the Foundational Model credits to Terminologia Anatomica, be shown? | Ruled on 2026-12-27: they stay out | Closed |
| Q-3 | The makers of some photographs of tissues do not say whose they are. Shown with those words (FR-053) or left out? | Ruled on 2026-12-27: shown with those words | Closed |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheSubjects`, `TestWhatTheTilesShow`; `ui/app`: `TestLaboratoryOpens`, `TestPeopleOpens`, `TestPlatesOpens`, `TestProcessesOpens`, `TestSeeingOpens`, `TestTheLayersOfTheBody`, `TestTheStructureOfTheDay`, `TestTheWaysOfTheSystems`, `TestTimelineOpens`, `TestTissuesOpens`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestTheWordForAPage`, `TestWhatStandsRoundABody` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestEveryPlate`, `TestWhatStandsRoundABody`, `TestWhoMadeThePhotographs`; `infrastructure/packed`: `TestEveryPhotographIsThere`; `infrastructure/sources`: `TestTheCreditsNameEverySource`, `TestTheWordsAreClean` |
| FR-004 | `cmd/packanatomica`: `TestAGoodListPasses`; `application`: `TestAboutTheseFigures`, `TestEverySourceIsNamed`; `infrastructure/sources`: `TestTheCreditsNameEverySource` |
| FR-005 | `application`: `TestEveryMoment`, `TestEveryPerson`, `TestWhatIsShortSideBySide`, `TestWhatNoSourceGives`, `TestWhatStandsBesideEveryPhotograph`; `infrastructure/packed`: `TestWhateverHasAPageIsToldOf`; `tests/fit`: `TestEveryStructureFits` |
| FR-006 | `application`: `TestABookmarkOfNothing`, `TestAKeptCell`, `TestAKeptExperiment`, `TestAKeptExperimentIsNamed`, `TestAKeptTouch`, `TestBookmarks`, `TestKeptPagesOfEntries`, `TestKeptPagesOfProcesses`, `TestWhatIsKeptIsMended`, `TestWhatIsKeptOfAStructureIsMended`, `TestWhatStandsRoundABody`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestTheArrowsOfAStructure`; `ui/app`: `TestLaboratoryOpens`, `TestPeopleOpens`, `TestPlatesOpens`, `TestProcessesOpens`, `TestSeeingOpens`, `TestTheLayersOfTheBody`, `TestTheStructureOfTheDay`, `TestTheWaysOfTheSystems`, `TestTimelineOpens`, `TestTissuesOpens` |
| FR-009 | `application`: `TestAKeptExperimentIsNamed`, `TestKeptPagesOfProcesses`, `TestOnlyThoseWithAPhotograph`, `TestOpensOnTheFrontPage`, `TestTheArrowsOfAPerson`, `TestTheSettingsStay`, `TestWhatIsKeptIsMended`, `TestWhatStaysWithAnotherPage`; `ui/app`: `TestAnExperimentAnswers`, `TestBookmarks` |
| FR-010 | `application`: `TestEverythingHasItsPage`; `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `application`: `TestAMicrographKeptApart`, `TestAPhotographKeptApart`, `TestAPlateKeptApartIsNotOnAWay`, `TestHowBodiesWereComeBy`, `TestShowingOneOrAll`, `TestWhatIsKeptApart`, `TestWhatStandsBesideAMoment`, `TestWhatTheTilesShow`, `TestWhereTheBodiesComeFrom`; `infrastructure/packed`: `TestWhatIsKeptApart`; `ui/app`: `TestAPlateKeptApart`, `TestAnEntryKeptApart`, `TestThePageOfEveryThing`; `tests/fit`: `TestPlatesFits` |
| FR-012 | `application`: `TestAChoiceThatCannotBeKept`, `TestShowingOneOrAll`; `ui/app`: `TestAPlateKeptApart`, `TestAnEntryKeptApart`, `TestTheQuestionLeaves` |
| FR-013 | `application`: `TestAboutTheseFigures`, `TestTheFirstStart`; `infrastructure/packed`: `TestNothingTellsOfAnybodysHealth`; `ui/app`: `TestTheFirstStart`; `tests/fit`: `TestAboutEndsAboveBack`, `TestTheNoticeFits` |
| FR-014 | `cmd/packanatomica`: `TestAGoodListPasses`; `application`: `TestATermOfAnotherSort`, `TestEverySentenceOfTheWays`, `TestEveryTerm`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`, `TestTheWordsAreClean`; `ui/app`: `TestThePageOfEveryThing`; `tests/fit`: `TestSeeingFits` |
| FR-015 | `application`: `TestEverythingHasItsPage`, `TestTheArticle` |
| FR-016 | the `ui/reader` and `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-017 | `application`: `TestEverythingHasItsPage`, `TestFinding`; `ui/app`: `TestFinding` |
| FR-018 | `application`: `TestNothingFound`; `ui/app`: `TestFinding` |
| FR-019 | `application`: `TestANoteOnTheHeart`, `TestEverythingHasItsPage` |
| FR-020 | the `ui/writing` tests, in reMarkablePro-common (`TestInkThatCannotBeSaved`) |
| FR-021 | `cmd/packanatomica`: `TestTheFontsHaveEveryLetter`; `infrastructure/sources`: `TestTheWordsAreClean`; the `wikipedia` tests, in reMarkablePro-common (`TestADrawingInAnotherLanguageIsLeftOut`) |
| FR-022 | `application`: `TestNoStructureOfTheDay`, `TestPointingAtAStructure`, `TestTheStructureOfTheDay`; `domain/body`: `TestForADay`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`, `TestThePlacesOfAStructure`, `TestThePlacesOfTheProcesses`, `TestThePlacesOfTheScale`, `TestTheSystemsAndTheirLists`; `tests/fit`: `TestTheFrontPageFits` |
| FR-025 | `application`: `TestEveryLayer`, `TestTheLayers`; `infrastructure/packed`: `TestThePicturesOfTheModels`; `ui/app`: `TestANameBesideTheFigure`, `TestTheLayersOfTheBody`; `ui/layout`: `TestThePagesOfTheBody`; `ui/paint`: `TestATouchOnACloserFigure`, `TestTheLinesOfTheNames`, `TestTheNamesBesideAFigure`; `tests/fit`: `TestTheLayersFit` |
| FR-026 | `application`: `TestATouchStays`, `TestEveryLayer`, `TestThePartsOfAPicture`, `TestTouchingAPartWithNoPage`, `TestTouchingARegion`, `TestTouchingTheLeftFemur`; `domain/body`: `TestPartsOfAPicture`; `infrastructure/packed`: `TestThePicturesOfTheModels`; `ui/app`: `TestTouchingTheFigure`; `ui/paint`: `TestThePartUnderATap`; `tests/fit`: `TestEveryPartTouchedFits` |
| FR-027 | `application`: `TestTouchingAPartWithNoPage`, `TestTouchingARegion`; `ui/paint`: `TestATouchOnACloserFigure`, `TestThePartUnderATap`; `tests/fit`: `TestTheRealPicturesFit`, `TestTheWhiteBesideARib` |
| FR-028 | `application`: `TestTheListOfALayer`, `TestTheListOfARegion`, `TestThePartsOfAPicture`; `ui/app`: `TestTheWaysWithinTheBody`; `tests/fit`: `TestTheLayersFit`, `TestTheRegionsFit` |
| FR-029 | `application`: `TestEveryPictureOfAModel`, `TestEveryRegion`, `TestTheArrowsOfAMoment`, `TestTheArrowsOfAPerson`, `TestTheModelsOfTheScale`; `infrastructure/packed`: `TestTheSidesOfTheBody`; `ui/paint`: `TestTheLiverIsOnTheRight`, `TestTheWordsOverAPicture` |
| FR-030 | `application`: `TestEveryPictureOfAModel`, `TestEveryRegion` |
| FR-031 | `application`: `TestAColourOfManyParts`, `TestAPartBorrowsItsWhole`, `TestEveryPictureSaysWhatItIs`, `TestWhatALayerLacks`, `TestWhatNoSourceGives`; `tests/fit`: `TestEveryStructureFits` |
| FR-032 | `application`: `TestThePagesAboutNoOneThing`, `TestWhatAPageOfASystemSays`, `TestWhereTheBodiesComeFrom`; `ui/app`: `TestTheHeartbeatLeadsToItsModels`, `TestThePicturesAndTheFacts`, `TestTheSharedWays`; `ui/layout`: `TestThePagesOfTheBody`; `tests/fit`: `TestTheLayersFit`, `TestTheOriginFits`, `TestTheRegionsFit` |
| FR-033 | `application`: `TestTheBiceps`; `infrastructure/packed`: `TestWhereSourcesDiffer`; `tests/fit`: `TestEveryStructureFits` |
| FR-034 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestWhereTheBodiesComeFrom`; `tests/fit`: `TestTheOriginFits` |
| FR-035 | `application`: `TestTheSystemsOfTheBody`, `TestWhatAPageOfASystemSays`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheWaysOfTheSystems`; `ui/layout`: `TestTheSystemsAndTheirLists`; `tests/fit`: `TestTheSystemsFit` |
| FR-036 | `application`: `TestTheCardiovascularSystem`, `TestWhatAPageOfASystemSays`; `ui/app`: `TestTheWaysOfTheSystems`, `TestWhatASystemLeadsTo`; `tests/fit`: `TestTheSystemsFit` |
| FR-037 | `application`: `TestAStructureInManyRegions`, `TestTheListOfASystem`, `TestThePagesAboutNoOneThing`, `TestThoseInNoSystem`, `TestWhatNoSourceGives`; `domain/body`: `TestWhereTheyBelong`; `ui/app`: `TestChoosingStructures`, `TestTheSharedWays`; `tests/fit`: `TestTheListsOfStructuresFit` |
| FR-038 | `application`: `TestEveryRegion`, `TestTheListOfTheRegions`, `TestThePagesAboutNoOneThing`, `TestTheThorax`; `domain/body`: `TestWhereTheyBelong`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheWaysOutOfARegion`, `TestTheWaysWithinTheBody`; `ui/layout`: `TestThePagesOfTheBody`; `tests/fit`: `TestTheRegionsFit` |
| FR-039 | `application`: `TestAStructureInManyRegions`, `TestChoosingStructures`, `TestTheListOfASystem`, `TestWhatTheListIsChosenBy`; `ui/app`: `TestChoosingStructures`; `ui/layout`: `TestTheSystemsAndTheirLists`; `tests/fit`: `TestTheChoicesFit`, `TestTheListsOfStructuresFit` |
| FR-040 | `application`: `TestNothingFits`; `ui/app`: `TestChoosingStructures`; `tests/fit`: `TestTheChoicesFit` |
| FR-041 | `application`: `TestTheHeart`, `TestTheListsOfAStructure`, `TestThePicturesOfAStructure`; `ui/app`: `TestThePicturesAndTheFacts`, `TestTheWaysOfTheHeart`; `ui/layout`: `TestThePlacesOfAStructure`; `ui/paint`: `TestAPointLiesInItsPart`, `TestNamesBesideAPicture`; `tests/fit`: `TestEveryStructureFits`, `TestTheRealPicturesFit` |
| FR-042 | `application`: `TestTheBiceps`, `TestThePicturesOfAStructure`; `ui/app`: `TestThePicturesAndTheFacts`; `tests/fit`: `TestEveryStructureFits` |
| FR-043 | `application`: `TestTheHeartCutOpen`, `TestWhatIsToldOfTwoHollows`; `ui/app`: `TestTheWaysOfTheHeart`; `ui/layout`: `TestThePlacesOfAStructure`; `tests/fit`: `TestEveryStructureFits` |
| FR-044 | `application`: `TestChangingThoseSideBySide`, `TestTheirOtherSide`, `TestThreeBonesSideBySide`, `TestWhatIsShortSideBySide`, `TestWhatMayStandBeside`; `ui/app`: `TestTheWaysSideBySide`; `ui/layout`: `TestThePlacesOfAStructure`; `tests/fit`: `TestStructuresSideBySideFit` |
| FR-045 | `application`: `TestChangingThoseSideBySide`, `TestWhatMayStandBeside`; `infrastructure/packed`: `TestThePicturesOfTheModels`; `ui/app`: `TestTheWaysSideBySide`; `tests/fit`: `TestStructuresSideBySideFit` |
| FR-046 | `application`: `TestEveryPictureSaysWhatItIs`, `TestWhatAPageOfASystemSays`; `tests/fit`: `TestEveryStructureFits`, `TestTheRealPicturesFit`, `TestTheSystemsFit` |
| FR-050 | `application`: `TestTheScale`; `infrastructure/packed`: `TestTheSteps`; `ui/app`: `TestFromTheScaleToAnEntry`; `ui/layout`: `TestThePlacesOfTheScale`; `tests/fit`: `TestTheScaleFits` |
| FR-051 | `application`: `TestOnlyThoseWithAPhotograph`, `TestTheLists`, `TestThePagesAboutNoOneThing`; `domain/tissues`: `TestOfAKind`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestFromTheScaleToAnEntry`; `ui/layout`: `TestAList`; `tests/fit`: `TestTheListsOfEntriesFit` |
| FR-052 | `application`: `TestCloser`, `TestTheArrowsOfAnEntry`, `TestTheRedBloodCell`; `infrastructure/packed`: `TestTheSteps`; `ui/app`: `TestTheWaysOfAnEntry`; `tests/fit`: `TestEveryEntryFits` |
| FR-053 | `application`: `TestAPhotographOfAStructure`, `TestTheRedBloodCell`, `TestWhatStandsBesideEveryPhotograph`; `infrastructure/packed`: `TestEveryPhotographIsThere`, `TestTheMicrographs`; `infrastructure/sources`: `TestTheWordsAreClean` |
| FR-054 | `application`: `TestAPartOfAPhotograph`, `TestAPhotographOfAStructure`, `TestLengths`, `TestWhatStandsBesideEveryPhotograph`; `infrastructure/packed`: `TestTheMicrographs`; `ui/paint`: `TestAPhotographThatCannotBeRead`, `TestTheBarIsAsLongAsItSays`; `tests/fit`: `TestEveryEntryFits` |
| FR-055 | `application`: `TestAPhotographOfAStructure`, `TestWhatStandsBesideEveryPhotograph`; `infrastructure/packed`: `TestTheMicrographs` |
| FR-056 | `application`: `TestWithoutAPhotograph`; `tests/fit`: `TestEveryEntryFits` |
| FR-057 | `application`: `TestHeLaIsNotHere` |
| FR-060 | `application`: `TestTheArrowsOfAProcess`, `TestTheProcesses`; `domain/processes`: `TestGroups`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestTheWaysOfAProcess`; `tests/fit`: `TestTheProcessesFit` |
| FR-061 | `application`: `TestOneProcess`; `ui/app`: `TestTheWaysOfAProcess`; `tests/fit`: `TestEveryProcessFits` |
| FR-062 | `application`: `TestThePagesAboutNoOneThing`, `TestTheSenses`, `TestTheSensesAreJoinedByTheSources`; `ui/app`: `TestTheWaysOfTheSenses`; `ui/layout`: `TestThePlacesOfTheProcesses`; `tests/fit`: `TestTheSensesFit` |
| FR-065 | `application`: `TestChoosingALineOfTime`, `TestTheListOfTheMoments`, `TestTheScaleOfTheYears`; `infrastructure/packed`: `TestTheMoments`, `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestTheLinesOfTime`; `tests/fit`: `TestEveryMomentFits`, `TestTimelineFits` |
| FR-066 | `application`: `TestChoosingALineOfTime`, `TestWhyMostAreInEurope`; `domain/history`: `TestMoments`; `ui/app`: `TestTheDatesStayWhenTheLinesChange`, `TestTheLinesOfTime`; `tests/fit`: `TestTimelineFits` |
| FR-067 | `application`: `TestEveryMoment`, `TestTheMomentOfHarvey`; `ui/app`: `TestTheWaysFromAMoment`; `tests/fit`: `TestEveryMomentFits` |
| FR-068 | `application`: `TestWhatIsNotSettled`; `infrastructure/packed`: `TestTheMoments`; `tests/fit`: `TestEveryMomentFits` |
| FR-069 | `application`: `TestHowBodiesWereComeBy` |
| FR-070 | `application`: `TestTheListOfThePeople`, `TestWhereThePeopleAreFrom`; `domain/history`: `TestMoments`, `TestPeopleAndPlates`; `infrastructure/packed`: `TestEveryPhotographIsThere`, `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestChoosingWhereTheyAreFrom`; `tests/fit`: `TestPeopleFits` |
| FR-071 | `application`: `TestEveryPerson`, `TestThePageOfVesalius`; `domain/history`: `TestPeopleAndPlates`; `ui/app`: `TestTheWaysFromAPerson`; `tests/fit`: `TestEveryPersonFits` |
| FR-072 | `application`: `TestEveryPerson`, `TestTheListOfThePeople`; `infrastructure/packed`: `TestThePeopleAndThePlates`; `tests/fit`: `TestEveryPersonFits`, `TestPeopleFits` |
| FR-075 | `application`: `TestTheListOfThePlates`, `TestThePlatesByMaker`; `infrastructure/packed`: `TestEveryPhotographIsThere`, `TestThePeopleAndThePlates`, `TestWhatIsBuiltIn`; `ui/app`: `TestTheListsOfThePlates`; `tests/fit`: `TestPlatesFits` |
| FR-076 | `application`: `TestEveryPlate`, `TestThePlateOfTheMuscles`; `ui/app`: `TestTheWayFromAPlate`; `tests/fit`: `TestEveryPlateFits` |
| FR-077 | `ui/app`: `TestAPlateCloser`; `tests/fit`: `TestThePartOfAPlate` |
| FR-078 | `application`: `TestWhatIsWrongInAPlate`; `infrastructure/packed`: `TestThePeopleAndThePlates`; `tests/fit`: `TestEveryPlateFits` |
| FR-079 | `application`: `TestThePlateOfAnAnimal`; `infrastructure/packed`: `TestThePeopleAndThePlates`; `tests/fit`: `TestEveryPlateFits` |
| FR-080 | `application`: `TestEverySentenceOfTheWays`, `TestGoingRoundTheWays`, `TestNoWayNamed`, `TestThePagesAboutNoOneThing`; `domain/seeing`: `TestFinding`; `infrastructure/packed`: `TestWhatIsBuiltIn`, `TestWhateverHasAPageIsToldOf`; `ui/app`: `TestSeeingOpens`, `TestTheSharedWays`; `tests/fit`: `TestSeeingFits` |
| FR-081 | `application`: `TestThePhotographOfAWay`, `TestTheWays`; `ui/app`: `TestAWayLeadsOn`; `tests/fit`: `TestSeeingFits` |
| FR-082 | `infrastructure/packed`: `TestNothingTellsOfAnybodysHealth` |
| FR-085 | `application`: `TestTheExperiments`, `TestTheExperimentsGoRound`; `domain/laboratory`: `TestTheBench`; `ui/app`: `TestLaboratoryOpens`; `tests/fit`: `TestLaboratoryFits` |
| FR-086 | `application`: `TestAKeptExperiment`, `TestEveryChartHoldsItsCurve`, `TestEveryExperimentIsFound`, `TestKnobsAndReset`; `domain/laboratory`: `TestSettings`; `ui/app`: `TestAnExperimentAnswers`; `tests/fit`: `TestEveryExperimentFitsAtItsLimits`, `TestEveryStepFits` |
| FR-087 | `application`: `TestTheLimits`; `domain/laboratory`: `TestEveryDialReachesItsLimits`, `TestSettings`; `tests/fit`: `TestEveryExperimentFitsAtItsLimits` |
| FR-088 | `application`: `TestTheResults`, `TestTubesEndOn`; `domain/laboratory`: `TestTheFirstTube`, `TestTube` |
| FR-089 | `application`: `TestTheResults`; `domain/laboratory`: `TestTheLawOverEverySetting`, `TestTube` |
| FR-090 | `application`: `TestTheResults`, `TestTubesEndOn`; `domain/laboratory`: `TestTheLawOverEverySetting`, `TestTube` |
| FR-091 | `application`: `TestTheResults`; `domain/laboratory`: `TestLever` |
| FR-092 | `application`: `TestTheResults`; `domain/laboratory`: `TestLens` |
| FR-093 | `application`: `TestNoImage`, `TestTheResults`; `domain/laboratory`: `TestLens` |
| FR-094 | `application`: `TestTheResults`, `TestTheSheetsChart`; `domain/laboratory`: `TestDiffusion`, `TestWhenASheetIsSteady` |
| FR-095 | `application`: `TestTheResults`; `domain/laboratory`: `TestHalfABeam`, `TestScanner` |
| FR-096 | `application`: `TestManyEnergies`, `TestTheHounsfieldChart`, `TestThePagesAboutNoOneThing`; `domain/laboratory`: `TestHounsfield`; `infrastructure/packed`: `TestTheBeams`; `ui/app`: `TestTheHounsfieldChartOpens`; `tests/fit`: `TestLaboratoryFits` |
| FR-097 | `application`: `TestTheExperiments` |
| FR-100 | `domain/laboratory`: `TestRod`, `TestHeat`, `TestBinding`, `TestPump`, `TestTheCasesOfTheLater`, `TestSettingsThatBoundEachOther`; `application`: `TestTheLaterResults`, `TestTheRodsDrawing`, `TestTheHeatsPage`, `TestTheBindingsPage`, `TestThePumpsPage`, `TestSettingsHeldBack`; `tests/fit`: `TestEveryExperimentFitsAtItsLimits`, `TestEveryStepFits` |
| FR-101 | `domain/body`: `TestWhatDiffers`; `application`: `TestHowBodiesDiffer`, `TestASortOfDifferences`; `infrastructure/packed`: `TestHowBodiesDiffer`; `ui/app`: `TestTheWaysToHowBodiesDiffer`; `tests/fit`: `TestHowBodiesDifferFits`, `TestEveryStructureFits` |
| FR-102 | `domain/laboratory`: `TestOsmosis`, `TestMembrane`, `TestTheMembraneRefuses`, `TestTheCasesOfOsmosisAndMembrane`; `application`: `TestOsmosisAndMembrane`, `TestTheSolutionsDrawing`, `TestTheMembranesDrawing`, `TestTheLinesOfTheTwo`, `TestTheMembranesLinesAreNamedApart`, `TestTheChargeHasNoNought`; `tests/fit`: `TestEveryExperimentFitsAtItsLimits` |
| FR-103 | `domain/body`: `TestWhatAQuizAsksFor`; `application`: `TestEveryQuestion`, `TestTheSortsOfAQuiz`, `TestAQuizKeepsNothing`; `infrastructure/sources`: `TestTheLargestSquares`, `TestWhatMayBeTouched`; `cmd/packanatomica`: `TestTheQuizIsUpToDate`; `ui/app`: `TestAQuiz`, `TestLeavingAQuiz`; `tests/fit`: `TestTheQuizFits` |
| FR-104 | `application`: `TestTheAnswers`, `TestAPartOfNoStructure`; `tests/fit`: `TestTheQuizFits` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packanatomica` against the sources themselves |
| NFR-ACCURATE-002 | `domain/laboratory`: every test |
| NFR-DIGITS-001 | `application`: `TestEveryChartHoldsItsCurve`, `TestTheResults` |
| NFR-GEOMETRY-001 | `infrastructure/packed`: `TestTheSidesOfTheBody` |
| NFR-COLOUR-001 | `application`: `TestAColourOfManyParts`; `ui/paint`: `TestAPartInColour`; `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common (`TestTextOnAHueIsTheOneThatReadsBest`) |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheColoursOfALayer`, `TestTheColoursOfARegion`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | `ui/paint`: `TestNamesOfAPictureThatCannotBeRead`; the `runtimelog` tests, in reMarkablePro-common |

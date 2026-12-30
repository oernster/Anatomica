# Anatomica

![The front page in landscape: the structure of the day beside the eight subjects](docs/anatomica-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/anatomica-front-portrait.png).*

A portrait of the human body, from the skeleton to the molecule, for the reMarkable Paper Pro. Its words
and pictures are built in, so they need no network.
A full Wikipedia article needs Wi-Fi the first time you open it.

**It is for learning and not for medicine.** It tells nothing about anybody's own health. Nobody qualified
in anatomy has read it: each statement names the source it was taken from.

> **Commercial licences available.** Anatomica is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the models of the
> body, the words and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who wants to know what the
parts of the body are called, how they work and how people came to know it.

## Who it is not for

- An unmodified tablet.
- Anyone with a question about their own body: ask a doctor. There is no sign of illness, no normal
  range, no dose and no first aid in it.
- Anyone who needs an authority for study or for work: nobody qualified has read it.
- Anyone who wants a picture of every organ: some are in neither model of the body and are told in words.

## What it does

- **Body:** the whole figure from the front and the back, layer by layer and region by region. Touch a part
  to learn its name.
- **Systems:** 399 structures in 11 systems and a group for the eye and the ear, with what each is and
  what it leads to; for three no source was read and their pages say so. Look inside the chest, the head and
  the pelvis; put two or three structures side by side.
- **Tissues and cells:** 40 tissues, 78 kinds of cell, 29 parts of cells and 16 molecules, with 109
  photographs through the microscope. Where a source does not say whose tissue it is, the page says so.
- **How it works:** 104 processes, 20 of them of the senses. The heartbeat is drawn step by step.
- **Timeline:** 89 moments, the laws and the wrongs among them.
- **People:** 48 of them, from seven parts of the world.
- **Plates:** 40 old pictures, with what was found wrong in some of them.
- **How bodies differ:** 41 structures that are not alike in everybody, each with a sentence of its source.
  A bar shows the share of people where one is given.
- **Quiz:** a name is asked for and you touch the part, among 110 of them. It counts nothing and keeps nothing.
- **Laboratory:** flow in a tube, a lever, a lens, diffusion through a sheet, what a scanner measures, the stretch
  of a rod, heat passed on, a binding curve, a pump, osmosis and the potential across a membrane. Set the
  figures and see the answer. Six ways of seeing inside a living body stand beside them.
- **Words of anatomists:** 129 terms, each explained by a source.
- **Structure of the day** on the front page.
- **Kept apart:** pictures of the dead, of people who gave no leave and of birth wait until you ask for them.
- **Find** anything by name.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Model, Microscope, Old plate, Worked out or Schematic. What
no source gives is written "not known". The two models lack most nerves and the vessels of the lymph;
BodyParts3D has no lungs beyond their airways. The laboratory is of an ideal tube, lever, lens, sheet, block, rod, plate, carrier,
pump and membrane, not of a body.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Models of the body | [BodyParts3D](https://dbarchive.biosciencedbc.jp/en/bodyparts3d/desc.html), © The Database Center for Life Science, CC BY 4.0; the Visible Human of the US National Library of Medicine, as Voxel-Man named his parts |
| Structures, cells, processes, moments, people and words | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; US public bodies |
| Photographs through the microscope and old plates | [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Figures of the scanner | the US National Bureau of Standards, 1969 |
| Formulas and constants of the laboratory | open papers, books and handbooks, each named on its page; the National Institute of Standards and Technology |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/Anatomica/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick Anatomica and press Install.
4. Open AppLoad on the tablet and start Anatomica.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/Anatomica.git
Set-Location Anatomica
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/Anatomica.git
cd Anatomica
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

Anatomica takes about 71 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

Anatomica is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to Anatomica" width="120"></a>

## Licence

© Oliver Ernster. Anatomica's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The models of the body, the words and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.

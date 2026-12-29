# What each licence covers

Anatomica's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses Anatomica.

The files are in `internal/infrastructure/packed/data`.

## Words

`structures.json`, `systems.json`, `entries.json`, `steps.json`, `processes.json`, `moments.json`, `people.json`,
`plates.json`, `terms.json` and `differences.json` hold whole sentences and facts of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. [SOURCES.md](SOURCES.md) names each article with the number of
  the revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

`ways.json` holds sentences of the US National Institutes of Health and the US Food and Drug
Administration. `attenuation.json` holds figures of NSRDS-NBS 29, published by the US National Bureau of
Standards in 1969. These are works of the government of the United States. `experiments.json` names the
source of each formula and limit beside it; so does the app.

## Names

The names of the structures, tissues and cells, with what is part of what, come from:

- **Uberon** v2026-11-05, under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/)
- **Foundational Model of Anatomy** 5.1.0, University of Washington, under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **Cell Ontology** v2026-12-22, under CC BY 4.0
- **Human Reference Atlas** 1.10, under CC BY 4.0

**Changed here:** only names of human anatomy are taken; the Latin ones and those the sources do not agree
on are left out.

## Pictures of the body models

The folder `views` holds pictures drawn from models of the body. The models themselves are not here.

- **BodyParts3D**, © The Database Center for Life Science licensed under
  [CC Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/)
- **Voxel-Man: Segmented Inner Organs of the Visible Human Male**, under CC BY. The Visible Human is a
  project of the US National Library of Medicine
- **Human Reference Atlas** 1.10, under CC BY 4.0

**Changed here:** drawn from chosen sides, some of them cut open; the colours are Anatomica's.

## Photographs, portraits and plates

The folder `photographs` holds pictures from Wikimedia Commons, some of them of the Wellcome Collection, each
under its own licence: CC0, CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made smaller.

You may use each under its own licence alone, without the GPL.

Anatomica is not connected with any of these bodies; it uses no emblem of theirs. Nobody qualified in
anatomy has read it.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.

package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// tissuesShots are the pages of tissues, cells and molecules.
func tissuesShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Tissues)
	add("tissues", p.Tissues(d.Head(), d.TheTissues()))
	for i, name := range []string{"tissue-list", "cell-list", "cell-part-list", "molecule-list"} {
		d.SeeSize(i)
		add(name, p.Entries(d.Head(), d.TheEntries(), 0))
	}
	entry := func(name string, of things.Ref) {
		d.See(of)
		var apart *application.HiddenPage
		if hidden, is := d.Hidden(); is {
			apart = &hidden
		}
		add(name, p.Entry(d.Head(), d.TheEntry(), apart, d.Article() != "", ""))
	}
	entry("cell", things.Ref{Kind: things.Cell, ID: "red-blood-cell"})
	d.SeeCloser()
	add("cell-closer", p.Closer(d.Head(), *d.TheEntry().Photo))
	d.PickEntryBeside()
	d.SeeEntry(0)
	add("cells-beside", p.SideBySide(d.Head(), d.SideBySide()))
	entry("cell-words", things.Ref{Kind: things.Cell, ID: "neuron"})
	entry("cell-apart", things.Ref{Kind: things.Cell, ID: "astrocyte"})
}

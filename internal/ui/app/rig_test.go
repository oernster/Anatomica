package app

import (
	"image"
	"slices"
	"testing"

	worded "remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"

	"anatomica/internal/application"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
	"anatomica/testkit"
)

// drawn is the real painter with the places it draws, its frames saying what
// was drawn in place of the drawing. Each subject's pages are in its own test.
type drawn struct {
	*paint.Painter
	atlaskit.Saying
}

func (p drawn) Front(of application.FrontPage) atlas.Drawn {
	return p.Said(p.Painter.Front(of), "front")
}

// Find is the app's own, which has another title than the shared one.
func (p drawn) Find(of worded.Search, page int) atlas.Drawn {
	return p.Said(p.Painter.Find(of, page), "find %q, %d rows, %s", of.Typed, len(of.Rows), of.None)
}

// Choices is the shared list of choices, which says nothing of itself.
func (p drawn) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.Said(atlas.Drawn{Frame: p.Painter.Choices(title, labels, marked)}, "choices %s", title).Frame
}

func (p drawn) Notice() atlas.Drawn { return p.Said(p.Painter.Notice(), "notice") }

func (p drawn) Hidden(h worded.Head, of application.HiddenPage, asks bool) atlas.Drawn {
	return p.Said(p.Painter.Hidden(h, of, asks), "hidden %s, asks %v", of.Name, asks)
}

// rig is the app over what is built in and the tablet it runs on. Its stores
// may be changed only between a frame seen and the next tap.
type rig struct {
	*atlaskit.Rig
	own   *testkit.Own
	store *commonkit.Kept[worded.State[application.Page]]
	// picture reads a photograph.
	picture func(key string, small bool) (image.Image, error)
}

func newRig(t *testing.T) *rig {
	return &rig{Rig: atlaskit.NewRig(t), own: testkit.NewOwn(), store: &commonkit.Kept[worded.State[application.Page]]{}, picture: commonkit.Picture}
}

// start runs the app until the test ends.
func (r *rig) start() {
	painter := func(g layout.Geometry) Painter {
		p := paint.New(g, r.Fonts, screens.About{}).Showing(atlas.Pictures{Read: r.picture, Log: r.Log}, paint.Models{Read: testkit.Model, Log: r.Log})
		return drawn{p, atlaskit.Says(p.Painter, r.Places)}
	}
	r.Runs(New(Deps{
		Tablet: r.Tablet(), Desk: application.Open(testkit.Sources(), r.own.Kept(), r.store, r.Books, r.Log),
		Painters: loop.Painters[Painter]{Landscape: painter(layout.Landscape), Portrait: painter(layout.Portrait)},
	}))
}

// opened is the app running, on the page a subject opens on.
func opened(t *testing.T, s application.Subject) *rig {
	r := newRig(t)
	r.start()
	r.Sees("front")
	if s != application.Front {
		r.Does(atlas.Open, slices.Index(application.Subjects, s))
	}
	return r
}

// over is the app running on a page that was kept.
func over(t *testing.T, of application.Page) *rig {
	r := newRig(t)
	r.store.State.Bookmarks = []application.Page{of}
	r.start()
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 1")
	r.Does(atlas.Bookmark, 0)
	return r
}

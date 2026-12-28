package shot

import (
	"anatomica/internal/application"
	"anatomica/internal/domain/things"
	"anatomica/internal/ui/paint"
)

// bodyShots are the pages of the body as the approved drawings have them: three of its layers, the
// thorax and where the bodies come from; then the lists.
func bodyShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Body)
	add("body", p.Body(d.Head(), d.TheBody()))
	add("body-list", p.BodyList(d.Head(), d.ListBody(), 0))
	d.ShowSide(true)
	d.ShowLayer(application.Muscles)
	add("body-muscles", p.Body(d.Head(), d.TheBody()))
	d.ShowSide(false)
	d.ShowLayer(application.Organs)
	add("body-organs", p.Body(d.Head(), d.TheBody()))
	d.See(things.Ref{Kind: things.Region, ID: "thorax"})
	add("body-region", p.Region(d.Head(), d.TheRegion()))
	add("body-regions", p.BodyList(d.Head(), d.ListRegions(), 0))
	d.SeeOrigin()
	add("body-origin", p.Origin(d.Head(), d.TheOrigin()))
	d.SeeQuiz()
	add("quiz", p.Quiz(d.Head(), d.TheQuiz()))
	of := d.TheQuiz()
	v := d.Body.Views.One(of.Figure.View)
	d.TouchQuiz(v.Holding(of.Chosen.Of.ID)[0])
	add("quiz-right", p.Quiz(d.Head(), d.TheQuiz()))
	d.TouchQuiz(v.Holding("parietal-bone")[0])
	add("quiz-missed", p.Quiz(d.Head(), d.TheQuiz()))
}

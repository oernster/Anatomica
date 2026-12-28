package application

import (
	"slices"

	"anatomica/internal/domain/body"
	"anatomica/internal/domain/things"
)

// quizSorts are the names of what a quiz asks for.
var quizSorts = [body.AskSorts]string{"All", "Bones", "Muscles", "The rest"}

// QuizState is how far a question has come.
type QuizState int

const (
	Asking QuizState = iota
	Right            // the part asked for was touched
	Missed           // another was (FR-104)
	Handed           // the reader asked to be shown it
)

// quizWords head what is said of each state.
var quizWords = map[QuizState]string{Asking: "Touch this part", Right: "Yes, that is it", Missed: "Another part", Handed: "Here it is"}

// quiz is the question showing. It stands beside the page and not in it, so that nothing of it is ever
// kept (FR-103); every copy of a desk has the same one.
type quiz struct {
	sort   body.Sort
	ask    body.Ask // empty before the first question
	state  QuizState
	number int // of the part touched
}

// The colours of the part asked for and of another that was touched.
const askedHue, touchedHue = "green", "orange"

// QuizRow names a part that has a colour, with why it has.
type QuizRow struct{ Hue, Says, Name string }

// QuizPage asks for a structure in a picture of a model that has no names on it. Answered, Rows and
// Marks say which part is which and Chosen tells of the one asked for.
type QuizPage struct {
	Sorts  []string // each with how many there are
	Sort   int
	State  QuizState
	Title  string
	Figure Figure
	Chosen Chosen
	Rows   []QuizRow
	Marks  []Beside
}

// SeeQuiz asks for a structure, any of a sort at first; QuizFor for one of another sort and AskAnother
// for another of the same.
func (d *Desk) SeeQuiz() {
	d.page.Subject, d.page.Body.View = Body, Quiz
	d.AskAnother()
}

func (d *Desk) QuizFor(sort int) {
	d.quiz.sort = body.Sort(sort)
	d.AskAnother()
}

func (d *Desk) AskAnother() {
	some := d.Body.AsksOf(d.quiz.sort)
	if others := slices.DeleteFunc(slices.Clone(some), func(a body.Ask) bool { return a == d.quiz.ask }); len(others) > 0 {
		some = others // never the same twice running
	}
	d.quiz.ask, d.quiz.state, d.quiz.number = some[d.own.Pick(len(some))], Asking, 0
}

// asked is the question showing; a quiz that was kept as a page starts with a new one.
func (d *Desk) asked() *quiz {
	if d.quiz.ask.Structure == "" {
		d.AskAnother()
	}
	return d.quiz
}

// TouchQuiz answers with the part of the picture with a number; 0 is no part and answers nothing.
func (d *Desk) TouchQuiz(number int) {
	q := d.asked()
	p := d.Body.Views.One(q.ask.View).Part(number)
	switch {
	case p == nil:
		return
	case slices.Contains(p.Of, q.ask.Structure):
		q.state = Right
	default:
		q.state = Missed
	}
	q.number = number
}

// ShowAsked shows the part asked for without a touch.
func (d *Desk) ShowAsked() { d.asked().state = Handed }

// TheQuiz is the question showing.
func (d *Desk) TheQuiz() QuizPage {
	q := d.asked()
	of := QuizPage{Sort: int(q.sort), State: q.state, Title: quizWords[q.state], Chosen: d.telling(q.ask.Structure)}
	for i, name := range quizSorts {
		of.Sorts = append(of.Sorts, name+" "+whole(float64(len(d.Body.AsksOf(body.Sort(i))))))
	}
	v, hues := d.Body.Views.One(q.ask.View), map[int]string{}
	marked := func(hue, says, name string, parts []int) {
		for _, n := range parts {
			hues[n] = hue
		}
		of.Rows, of.Marks = append(of.Rows, QuizRow{hue, says, name}), append(of.Marks, Beside{Name: name, Parts: parts})
	}
	const touched, asked = "You touched", "Asked for"
	parts := v.Holding(q.ask.Structure)
	switch q.state {
	case Right:
		marked(askedHue, touched, of.Chosen.Name, parts)
	case Handed:
		marked(askedHue, asked, of.Chosen.Name, parts)
	case Missed:
		name, other := d.touchedInstead(v, q.number)
		marked(touchedHue, touched, name, slices.DeleteFunc(other, func(n int) bool { return slices.Contains(parts, n) }))
		marked(askedHue, asked, of.Chosen.Name, parts)
	}
	of.Figure = figureOf(v, hues)
	of.Figure.Caption = sideSeen(v.Seen) // what the picture shows may be the answer
	return of
}

// touchedInstead is the name of a part with all that belong to the same structure.
func (d *Desk) touchedInstead(v *body.View, number int) (string, []int) {
	p := v.Part(number)
	if len(p.Of) == 0 {
		return p.Name, []int{number}
	}
	return d.NameOf(things.Ref{Kind: things.Structure, ID: p.Of[0]}), v.Holding(p.Of[0])
}

// quizCredits name whose body it is with, once they show, whose words (FR-003).
func (d *Desk) quizCredits() string {
	of, words := d.TheQuiz(), ""
	if from := d.WordsOf(of.Chosen.Of); of.State != Asking && len(from) > 0 {
		words = " Words: " + wordsLine(from) + "."
	}
	return "Model: " + of.Figure.Credit + "." + words
}

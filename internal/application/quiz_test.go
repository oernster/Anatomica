package application_test

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	. "anatomica/internal/application"
	"anatomica/internal/domain/body"
)

// asking is the desk at a question.
func asking() desk {
	d := opened()
	d.SeeQuiz()
	return d
}

// other is a part of the picture of a question that is not asked for, with a structure or without.
func (d desk) other(of QuizPage, bare bool) int {
	return 1 + slices.IndexFunc(d.Body.Views.One(of.Figure.View).Parts, func(p body.Part) bool {
		return p.Name != "" && (len(p.Of) == 0) == bare && !slices.Contains(p.Of, of.Chosen.Of.ID)
	})
}

// FR-103: every structure that may be asked for is in its picture, has a name and words; the picture
// does not name it before the answer.
func TestEveryQuestion(t *testing.T) {
	t.Parallel()
	d := asking()
	all := d.Body.Asks()
	for i, a := range all {
		d.own.Picks = i
		for tries := 0; tries < len(all) && d.TheQuiz().Chosen.Of.ID != a.Structure; tries++ {
			d.AskAnother() // the one before is left out of the count
		}
		of := d.TheQuiz()
		same(t, "what is asked", of.Chosen.Of.ID, a.Structure)
		same(t, a.Structure+" has words", of.Chosen.Name != "" && len(of.Chosen.Told) > 0, true)
		same(t, a.Structure+" is not given away", of.State == Asking && len(of.Figure.Hues)+len(of.Rows)+len(of.Marks) == 0 && strings.HasPrefix(of.Figure.Caption, "seen from"), true)
		d.TouchQuiz(d.Body.Views.One(a.View).Holding(a.Structure)[0])
		same(t, a.Structure+" is right", d.TheQuiz().State, Right)
		d.AskAnother()
	}
}

// FR-103: the sorts say how many there are, a question is of its sort and none comes twice running.
func TestTheSortsOfAQuiz(t *testing.T) {
	t.Parallel()
	d := asking()
	of := d.TheQuiz()
	total := len(d.Body.Asks())
	same(t, "the sorts", len(of.Sorts), int(body.AskSorts))
	same(t, "all of them", of.Sorts[0], "All "+strconv.Itoa(total))
	sum := 0
	for i := body.Bones; i < body.AskSorts; i++ {
		d.QuizFor(int(i))
		some := d.Body.AsksOf(i)
		sum += len(some)
		of := d.TheQuiz()
		same(t, "the sort", of.Sort, int(i))
		same(t, "one of the sort", slices.ContainsFunc(some, func(a body.Ask) bool { return a.Structure == of.Chosen.Of.ID }), true)
		d.AskAnother()
		same(t, "another", d.TheQuiz().Chosen.Of != of.Chosen.Of, true)
	}
	same(t, "every one has a sort", sum, total)
}

// FR-104: another part is named with the one asked for, each in its own colour; paper answers nothing.
func TestTheAnswers(t *testing.T) {
	t.Parallel()
	d := asking()
	of := d.TheQuiz()
	d.TouchQuiz(0)
	same(t, "paper", d.TheQuiz().State, Asking)
	same(t, "only the model is credited", strings.Contains(d.Head().Credit, "Words:"), false)
	n := d.other(of, false)
	d.TouchQuiz(n)
	missed := d.TheQuiz()
	same(t, "missed", missed.State, Missed)
	same(t, "two are named", len(missed.Rows) == 2 && len(missed.Marks) == 2, true)
	same(t, "the one touched", missed.Figure.Hues[n], missed.Rows[0].Hue)
	same(t, "the one asked for", missed.Rows[1].Name, of.Chosen.Name)
	same(t, "two colours", missed.Rows[0].Hue != missed.Rows[1].Hue, true)
	same(t, "the words are credited", strings.Contains(d.Head().Credit, "Words:"), true)
	d.AskAnother()
	d.ShowAsked()
	shown := d.TheQuiz()
	same(t, "shown", shown.State == Handed && len(shown.Rows) == 1 && len(shown.Figure.Hues) > 0, true)
}

// FR-104: a part that belongs to no structure of ours is named as the model names it.
func TestAPartOfNoStructure(t *testing.T) {
	t.Parallel()
	d := asking()
	for i := range d.Body.Asks() {
		d.own.Picks = i
		d.AskAnother()
		of := d.TheQuiz()
		n := d.other(of, true)
		if n == 0 {
			continue
		}
		d.TouchQuiz(n)
		same(t, "its name", d.TheQuiz().Rows[0].Name, d.Body.Views.One(of.Figure.View).Part(n).Name)
		return
	}
	t.Error("every part of every picture has a structure")
}

// FR-103: nothing of a quiz is kept: not in what is written, nor in the page a bookmark has.
func TestAQuizKeepsNothing(t *testing.T) {
	t.Parallel()
	d := opened()
	before, chosen := d.kept.State, d.own.Choices
	d.SeeQuiz()
	d.TouchQuiz(d.other(d.TheQuiz(), false))
	d.AskAnother()
	d.ShowAsked()
	d.Show(Body)
	same(t, "what is kept", reflect.DeepEqual(before, d.kept.State), true)
	same(t, "what is chosen", reflect.DeepEqual(chosen, d.own.Choices), true)
	marked := opened(Page{Subject: Body, Body: BodyAt{View: Quiz}})
	marked.Return(0)
	same(t, "a kept page asks afresh", marked.Head().Title == "Quiz" && marked.TheQuiz().State == Asking && marked.TheQuiz().Chosen.Name != "", true)
}

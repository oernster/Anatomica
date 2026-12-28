package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"anatomica/internal/application"
	"anatomica/internal/ui/paint"
)

func (p drawn) Quiz(h worded.Head, of application.QuizPage) atlas.Drawn {
	return p.Said(p.Painter.Quiz(h, of), "quiz: state %d, sort %d, %s", of.State, of.Sort, of.Chosen.Name)
}

// FR-103, FR-104: a question is asked, answered with a touch and followed by another; its structure
// opens and the quiz leads back to the body.
func TestAQuiz(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Body)
	r.Sees("body: Bones")
	r.Does(paint.SeeQuiz, 0)
	r.Sees("quiz: state 0, sort 0, Skull")
	r.Does(paint.TouchQuiz, 0) // the middle of the picture, which is some part
	r.Sees("quiz: state ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("quiz: state ")
	r.Does(paint.AskAnother, 0)
	r.Sees("quiz: state 0, sort 0")
	r.Does(paint.ShowAsked, 0)
	r.Sees("quiz: state 3, sort 0")
	r.Does(paint.QuizFor, 1)
	r.Sees("quiz: state 0, sort 1")
	r.Does(paint.ShowAsked, 0)
	r.Sees("quiz: state 3, sort 1")
	r.Does(paint.OpenAsked, 0)
	r.Sees("structure")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// The way out of a quiz.
func TestLeavingAQuiz(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Body)
	r.Sees("body: Bones")
	r.Does(paint.SeeQuiz, 0)
	r.Sees("quiz: state 0")
	r.Does(paint.LeaveQuiz, 0)
	r.Sees("body: Bones, back false")
}

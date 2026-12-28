package shot

import (
	"time"

	"remarkablepro-common/domain/dates"

	"anatomica/internal/application"
)

// day is that of the pictures of the screens: its structure is the one of the approved drawing.
var day = dates.Date{Year: 2027, Month: time.February, Day: 13}

// nowhere keeps no choice: everything kept apart stays apart and what the app is not for was read.
type nowhere struct{}

func (nowhere) Read() (application.Choice, error) { return application.Choice{Told: true}, nil }
func (nowhere) Write(application.Choice) error    { return nil }

// asked is the place of the temporal bone among all that a quiz asks for, as in the approved drawing.
const asked = 8

// Sample is the clock, the choices and the question of the pictures of the screens.
func Sample() application.Own {
	return application.Own{Today: func() dates.Date { return day }, Choices: nowhere{}, Pick: func(int) int { return asked }}
}

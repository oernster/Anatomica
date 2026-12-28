// Command packanatomica holds the data built into the app to its published sources
// (REQUIREMENTS.md 4.1) and makes the photographs. The lists it reads are the ones built in,
// kept by hand in internal/infrastructure/packed/data: it says what is wrong and changes none of
// them but what a quiz may ask for, which it measures in the pictures of the models. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packanatomica
//	go run ./cmd/packanatomica -only photographs
//	go run ./cmd/packanatomica -kept
package main

import (
	_ "image/gif" // two plates are published as one

	shared "remarkablepro-common/infrastructure/sources"

	"anatomica/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "Anatomica-research/0.1 (https://paperdev.ink/)"

// packer is what the parts work with.
type packer struct {
	shared.Holding
	all packed.All
}

// parts are what can be done alone, in the order it is done.
func (p packer) parts() []shared.Part {
	return []shared.Part{{Name: "articles", Do: p.articles}, {Name: "pages", Do: p.pages}, {Name: "photographs", Do: p.photographs}, {Name: "quiz", Do: p.quiz}, {Name: "credits", Do: p.writeCredits}}
}

func main() {
	shared.Command(agent, func(by shared.Holding) ([]shared.Part, error) {
		all, err := packed.Load()
		return packer{Holding: by, all: all}.parts(), err
	})
}

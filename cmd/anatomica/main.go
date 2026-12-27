// Command anatomica is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"anatomica"
	"anatomica/internal/application"
	"anatomica/internal/infrastructure/packed"
	"anatomica/internal/ui/app"
	"anatomica/internal/ui/layout"
	"anatomica/internal/ui/paint"
)

const (
	appName     = "anatomica"
	stateFile   = "state.json"
	choicesFile = "choices.json" // what the reader has chosen for good
	notesDir    = "notes"
	// stateFormat and choicesFormat version those files.
	stateFormat, choicesFormat = 1, 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, anatomica.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: anatomica.Manifest, Logo: anatomica.Logo, Subtitle: application.Subtitle, Version: anatomica.Version,
		Licence: anatomica.Licence, Address: anatomica.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	info.About.Notice = []string{application.Disclaimer}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	all, err := packed.Load()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures, models := atlas.Pictures{Read: packed.Picture, Log: log}, paint.Models{Read: packed.View, Log: log}
	own := application.Own{Today: clock.Today, Choices: statefile.New[application.Choice](filepath.Join(session.Config, choicesFile), choicesFormat)}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, anatomica.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Desk: application.Open(application.Sources(all), own, statefile.New[worded.State[application.Page]](filepath.Join(session.Config, stateFile), stateFormat),
			notebooks.In(filepath.Join(session.Config, notesDir), log), log),
		Painters: loop.Painters[app.Painter]{
			Landscape: paint.New(layout.Landscape, fonts, info.About).Showing(pictures, models), Portrait: paint.New(layout.Portrait, fonts, info.About).Showing(pictures, models),
		},
	}).Run(ctx)
	return 0
}

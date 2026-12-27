package application

import "anatomica/internal/domain/things"

// The pages one subject leads to in another that are about no one thing; See shows that of a
// thing. What was chosen or left elsewhere stays.

// SeeRegions shows the page of a region last looked at, else that of the first (FR-038); SeeOrigin
// where the bodies of the models are from (FR-032).
func (d *Desk) SeeRegions() {
	d.page.Subject, d.page.Body.View = Body, OneRegion
	if d.page.Body.Region == "" {
		d.page.Body.Region = d.Body.Regions.All()[0].ID
	}
}

func (d *Desk) SeeOrigin() { d.page.Subject, d.page.Body.View = Body, Origin }

// SeeTissues lists the tissues, the first of the sizes the body is made of (FR-051).
func (d *Desk) SeeTissues() {
	d.page.Subject, d.page.Tissues.View, d.page.Tissues.Kind = Tissues, AllOfAKind, things.Tissue
}

// SeeUnplaced lists the structures in no system (FR-037).
func (d *Desk) SeeUnplaced() { d.page.Subject, d.page.Systems.View = Systems, InNoSystem }

// SeeSenses shows the page of the senses (FR-062).
func (d *Desk) SeeSenses() { d.page.Subject, d.page.Processes.View = Processes, TheSenses }

// SeeWays shows the ways of seeing inside (FR-080); SeeHounsfield the chart of one material at many
// energies (FR-096).
func (d *Desk) SeeWays()       { d.page.Subject, d.page.Laboratory.View = Laboratory, WaysOfSeeing }
func (d *Desk) SeeHounsfield() { d.page.Subject, d.page.Laboratory.View = Laboratory, HounsfieldChart }

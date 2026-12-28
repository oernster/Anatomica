package laboratory

import "testing"

// later are the values of the experiments that stand after the scanner, as testdata has them.
type later struct {
	Rod []struct {
		Case                                  string
		Pull, Outer, Inner, Length, Stiffness number
		Area, Stress, Strain, Growth          number
	}
	Heat []struct {
		Case                                    string
		K, H, Emissivity, Warm, Cool, Thickness number
		Conducted, Carried, Radiated            number
	}
	Binding []struct {
		Case                             string
		Pressure, Half, Steepness, Taken number
	}
	Pump []struct {
		Case string
		Pump
		Moved, Work, EachMinute int
	}
	Osmosis []struct {
		Case                      string
		Particles                 int
		Dissolved, Warm, Pressure number
	}
	Membrane []struct {
		Case                      string
		Charge                    int
		Outside, Inside, Warm, MV number
	}
}

// FR-100: a rod, its area, its stress, its strain and what it grows by.
func TestRod(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Rod {
		r := Rod{Pull: Newtons(c.Pull), Outer: Metres(c.Outer), Inner: Metres(c.Inner), Length: Metres(c.Length), Stiffness: Pascals(c.Stiffness)}
		close(t, c.Case+": area", float64(r.Area()), c.Area, near)
		close(t, c.Case+": stress", float64(r.Stress()), c.Stress, near)
		close(t, c.Case+": strain", r.Strain(), c.Strain, near)
		close(t, c.Case+": growth", float64(r.Growth()), c.Growth, near)
	}
	close(t, "the first rod in µm", float64(FirstRod.Rod().Growth())*1e6, 3.1830988618379067, near)
}

// FR-100: heat by the three ways; two sides alike pass on 0 itself.
func TestHeat(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Heat {
		p := Passing{WattsPerMetreKelvin(c.K), Metres(c.Thickness), WattsPerSquareKelvin(c.H), float64(c.Emissivity), Kelvin(c.Warm), Kelvin(c.Cool)}
		close(t, c.Case+": conducted", float64(p.Conducted()), c.Conducted, near)
		close(t, c.Case+": carried", float64(p.Carried()), c.Carried, near)
		close(t, c.Case+": radiated", float64(p.Radiated()), c.Radiated, near)
	}
	close(t, "the first wall", float64(FirstHeat.Passing().Conducted()), 500, near)
}

// FR-100: the share of places taken; the pressure of a share is the way back from it.
func TestBinding(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Binding {
		of := Carrier{float64(c.Half), float64(c.Steepness)}
		got := of.Taken(float64(c.Pressure))
		close(t, c.Case, got, c.Taken, near)
		if got > 0 {
			close(t, c.Case+", back", of.Pressure(got), c.Pressure, near)
		}
	}
	first := FirstBinding.Carrier()
	for share, told := range map[float64]bool{0: false, .19: false, LeastTold: true, .5: true, MostTold: true, .81: false} {
		if Told(share) != told {
			t.Errorf("that %v is told is %v", share, !told)
		}
	}
	// The ends of what is told are told themselves, whatever the last digit of the sum is.
	for _, share := range []float64{LeastTold, MostTold} {
		if !Told(first.Taken(first.Pressure(share))) {
			t.Errorf("the end at %v is not told", share)
		}
	}
}

// FR-100: what a pump moves and the area of its loop.
func TestPump(t *testing.T) {
	t.Parallel()
	for _, c := range read(t).Pump {
		if c.Pump.Moved() != c.Moved || c.Pump.Work() != c.Work || c.Pump.EachMinute() != c.EachMinute {
			t.Errorf("%s: %d, %d and %d", c.Case, c.Pump.Moved(), c.Pump.Work(), c.Pump.EachMinute())
		}
	}
	if got := FirstPump.Pump().Work(); got != 3300 {
		t.Errorf("the first loop is %d", got)
	}
}

// NFR-ACCURATE-002: the four have the 16 cases that were worked out for them.
func TestTheCasesOfTheLater(t *testing.T) {
	t.Parallel()
	c := read(t)
	if n := len(c.Rod) + len(c.Heat) + len(c.Binding) + len(c.Pump); n != 16 {
		t.Errorf("%d cases", n)
	}
}

// FR-087: a rod always has a wall and the warm side is never the cooler, whichever is moved.
func TestSettingsThatBoundEachOther(t *testing.T) {
	t.Parallel()
	hollow := RodSet{Pull: 200, Stiffness: 20, Outer: 10, Inner: 9}
	if hollow.Hollow().Most != 9 || hollow.Wide().Least != 10 || !hollow.Holds() {
		t.Errorf("%v goes to %d and %d", hollow, hollow.Hollow().Most, hollow.Wide().Least)
	}
	if hollow.Inner = 10; hollow.Holds() {
		t.Error("a rod without a wall holds")
	}
	even := FirstHeat
	even.Warm = even.Cool
	if even.Warmer().Least != even.Cool || even.Cooler().Most != even.Warm || !even.Holds() {
		t.Errorf("%v goes to %d and %d", even, even.Warmer().Least, even.Cooler().Most)
	}
	if even.Cool++; even.Holds() {
		t.Error("the warm side is the cooler")
	}
}

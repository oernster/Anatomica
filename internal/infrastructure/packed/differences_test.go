package packed

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"anatomica/internal/domain/body"
)

// judging are words that make one body the measure of others or tell of one sex or of the ill: no
// sentence on how bodies differ has one (FR-101).
var judging = regexp.MustCompile(`(?i)\b(normal\w*|usual\w*|abnormal\w*|ordinar\w*|patients?|disease\w*|wom[ae]n|m[ae]n|m?ales?|females?)\b`)

// written are the shares a sentence writes in letters.
var written = map[float64]string{39: "Thirty-nine percent"}

// FR-101: each difference is one whole sentence that judges nobody. A share is one the sentence
// itself gives.
func TestHowBodiesDiffer(t *testing.T) {
	t.Parallel()
	l, shares := load(t).Body, 0
	for _, sort := range body.Sorts {
		if len(l.Differing(sort)) == 0 {
			t.Errorf("nothing differs among %q", sort)
		}
	}
	for _, d := range l.Differing("") {
		says := d.Words.Sentences[0]
		if judging.MatchString(says) || !strings.HasSuffix(says, ".") {
			t.Errorf("%s: %q", d.Of, says)
		}
		if d.Share == 0 {
			continue
		}
		shares++
		n := strconv.FormatFloat(d.Share, 'g', -1, 64)
		if !strings.Contains(says, n+"%") && !strings.Contains(says, n+" percent") && (written[d.Share] == "" || !strings.Contains(says, written[d.Share])) {
			t.Errorf("%s: %s of a hundred is not in %q", d.Of, n, says)
		}
	}
	if shares != 9 {
		t.Errorf("%d give one share", shares)
	}
	for _, planted := range []string{"The normal form has two heads.", "In men it is longer.", "It is larger in females."} {
		if !judging.MatchString(planted) {
			t.Errorf("%q goes unseen", planted)
		}
	}
}

package aurelio

import "testing"

func TestQuotes(t *testing.T) {
	for _, e := range Quotes {
		if e.Ref == "" || e.English == "" || e.Italian == "" || e.Greek == "" {
			t.Errorf("incomplete entry: %+v", e)
		}
	}
	e := Quotes[0]
	if e.Text(English) != e.English || e.Text(Italian) != e.Italian || e.Text(AncientGreek) != e.Greek || e.Text(Lang(99)) != e.English {
		t.Error("Text picked the wrong language")
	}
	if Quote(Italian) == "" {
		t.Error("empty quote")
	}
}

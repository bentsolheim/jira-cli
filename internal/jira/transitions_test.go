package jira

import "testing"

func TestFindTransition(t *testing.T) {
	trs := []Transition{
		{ID: "11", Name: "Start", To: &Status{Name: "I gang"}},
		{ID: "21", Name: "Ferdig", To: &Status{Name: "Lukket"}},
		{ID: "31", Name: "Avvis", To: &Status{Name: "Lukket"}},
	}
	cases := []struct {
		target, wantID string
		wantErr        bool
	}{
		{"i gang", "11", false},
		{"Ferdig", "21", false},
		{"31", "31", false},
		{"Lukket", "", true},
		{"QA", "", true},
	}
	for _, c := range cases {
		got, err := FindTransition(trs, c.target)
		if c.wantErr {
			if err == nil {
				t.Errorf("%q: expected error, got %s", c.target, got.ID)
			}
			continue
		}
		if err != nil || got.ID != c.wantID {
			t.Errorf("%q: got %v, %v; want %s", c.target, got, err, c.wantID)
		}
	}
}

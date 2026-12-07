package main

import "testing"

func TestApproved(t *testing.T) {
	cases := map[string]bool{
		"## Findings\n- none\n\nVERDICT: APPROVED":              true,
		"findings\n**VERDICT: APPROVED**\n":                     true,
		"VERDICT: CHANGES_REQUESTED":                            false,
		"VERDICT: APPROVED\nbut actually this is broken, sorry": false,
		"": false,
	}
	for in, want := range cases {
		if got := approved(in); got != want {
			t.Errorf("approved(%q) = %v, want %v", in, got, want)
		}
	}
}

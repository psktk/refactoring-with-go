package main

import (
	"fmt"
	"testing"
)

func TestCalcAmountTragedy(t *testing.T) {
	cases := []struct {
		audience int
		amount   float64
	}{
		{audience: 30, amount: 40000.0},
		{audience: 31, amount: 41000.0},
	}

	for _, c := range cases {
		name := fmt.Sprintf("when audience = %v should return %0.1f", c.audience, c.amount)
		t.Run(name, func(t *testing.T) {
			got := calcAmountTragedy(c.audience)

			if c.amount != got {
				t.Errorf("expect %v but got %v", c.amount, got)
			}
		})
	}
}

func TestCalcAmountComedy(t *testing.T) {
	cases := []struct {
		audience int
		amount   float64
	}{
		{audience: 0, amount: 30000.0},
		{audience: 1, amount: 30300.0},
		{audience: 20, amount: 36000.0},
		{audience: 21, amount: 46800.0},
		{audience: 22, amount: 47600.0},
	}

	for _, c := range cases {
		name := fmt.Sprintf("when audience = %v should return %0.1f", c.audience, c.amount)
		t.Run(name, func(t *testing.T) {
			got := calcAmountComedy(c.audience)

			if c.amount != got {
				t.Errorf("expect %v but got %v", c.amount, got)
			}
		})
	}
}

func TestCalcVolumeCredits(t *testing.T) {
	cases := []struct {
		playType string
		audience int
		want     float64
	}{
		{playType: "any", audience: 0, want: 0.0},
		{playType: "any", audience: 29, want: 0.0},
		{playType: "any", audience: 30, want: 0.0},
		{playType: "any", audience: 31, want: 1.0},
		{playType: "any", audience: 32, want: 2.0},
		{playType: "comedy", audience: 0, want: 0.0},
		{playType: "comedy", audience: 4, want: 0.0},
		{playType: "comedy", audience: 5, want: 1.0},
		{playType: "comedy", audience: 6, want: 1.0},
		{playType: "comedy", audience: 9, want: 1.0},
		{playType: "comedy", audience: 10, want: 2.0},
		{playType: "comedy", audience: 11, want: 2.0},
		{playType: "comedy", audience: 29, want: 5.0},
		{playType: "comedy", audience: 30, want: 6.0},
		{playType: "comedy", audience: 31, want: 7.0},
		{playType: "comedy", audience: 32, want: 8.0},
		{playType: "comedy", audience: 33, want: 9.0},
		{playType: "comedy", audience: 34, want: 10.0},
		{playType: "comedy", audience: 35, want: 12.0},
		{playType: "comedy", audience: 36, want: 13.0},
	}

	for _, c := range cases {
		not := func(playType string) string {
			if playType == "comedy" {
				return ""
			}
			return "not"
		}(c.playType)
		name := fmt.Sprintf("when playType is %s comedy and audience = %v should return %0.1f", not, c.audience, c.want)

		t.Run(name, func(t *testing.T) {
			got := calcVolumeCredits(c.playType, c.audience)

			if c.want != got {
				t.Errorf("expect %v but got %v", c.want, got)
			}
		})
	}
}

func TestPrintBill(t *testing.T) {
	inv := Invoice{
		Customer: "Bigco",
		Performances: []Performance{
			{PlayID: "hamlet", Audience: 55},
			{PlayID: "as-like", Audience: 35},
			{PlayID: "othello", Audience: 40},
		}}
	plays := map[string]map[string]string{
		"hamlet":  {"name": "Hamlet", "type": "tragedy"},
		"as-like": {"name": "As You Like It", "type": "comedy"},
		"othello": {"name": "Othello", "type": "tragedy"},
	}

	bill := statement(inv, plays)

	exp := `Statement for Bigco
  Hamlet: $650.00 (55 seats)
  As You Like It: $580.00 (35 seats)
  Othello: $500.00 (40 seats)
Amount owed is $1730.00
you earned 47 credits
`

	if exp != bill {
		t.Errorf("expect %q but got %q", exp, bill)
	}
}

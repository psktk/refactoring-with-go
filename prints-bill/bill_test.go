package main

import (
	"fmt"
	"testing"
)

func TestPrintBill(t *testing.T) {
	inv := Invoice{
		Customer: "Bigco",
		Performances: []Performance{
			{PlayID: "hamlet", Audience: 55},
			{PlayID: "as-like", Audience: 35},
			{PlayID: "othello", Audience: 40},
		}}
	plays := Plays{
		"hamlet":  {Name: "Hamlet", Type: "tragedy"},
		"as-like": {Name: "As You Like It", Type: "comedy"},
		"othello": {Name: "Othello", Type: "tragedy"},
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

func TestCalcAmountTragedy(t *testing.T) {
	cases := []struct {
		audience int
		amount   float64
	}{
		{audience: 29, amount: 40000.0},
		{audience: 30, amount: 40000.0},
		{audience: 31, amount: 41000.0},
		{audience: 32, amount: 42000.0},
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

package main

import (
	"testing"
)

func TestCalcAmountTragedy(t *testing.T) {
	t.Run("when audience <= 30 should return 40000.0", func(t *testing.T) {
		want := 40000.0
		got := calcAmountTragedy(30)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})

	t.Run("when audience = 31 should return 41000.0", func(t *testing.T) {
		want := 41000.0
		got := calcAmountTragedy(31)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})
}

func TestCalcAmountComedy(t *testing.T) {
	t.Run("when audience = 0 should return 30000.0", func(t *testing.T) {
		want := 30000.0
		got := calcAmountComedy(0)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})

	t.Run("when audience = 1 should return 30300.0", func(t *testing.T) {
		want := 30300.0
		got := calcAmountComedy(1)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})

	t.Run("when audience = 20 should return 36000.0", func(t *testing.T) {
		want := 36000.0
		got := calcAmountComedy(20)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})

	t.Run("when audience = 21 should return 46800.0", func(t *testing.T) {
		want := 46800.0
		got := calcAmountComedy(21)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})

	t.Run("when audience = 22 should return 47600.0", func(t *testing.T) {
		want := 47600.0
		got := calcAmountComedy(22)

		if want != got {
			t.Errorf("expect %v but got %v", want, got)
		}
	})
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

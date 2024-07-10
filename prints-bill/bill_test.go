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

func TestBaseCredits(t *testing.T) {
	cases := []struct {
		audience int
		credits  float64
	}{
		{audience: 0, credits: 0.0},
		{audience: 29, credits: 0.0},
		{audience: 30, credits: 0.0},
		{audience: 31, credits: 1.0},
		{audience: 32, credits: 2.0},
	}

	for _, c := range cases {
		name := fmt.Sprintf("when audience = %v should return %0.1f", c.audience, c.credits)
		t.Run(name, func(t *testing.T) {
			got := baseCredits(c.audience)

			if c.credits != got {
				t.Errorf("expect %v but got %v", c.credits, got)
			}
		})
	}
}

func TestExtraCredits(t *testing.T) {
	cases := []struct {
		audience int
		credits  float64
	}{
		{audience: 0, credits: 0.0},
		{audience: 4, credits: 0.0},
		{audience: 5, credits: 1.0},
		{audience: 6, credits: 1.0},
		{audience: 9, credits: 1.0},
		{audience: 10, credits: 2.0},
		{audience: 11, credits: 2.0},
	}

	for _, c := range cases {
		name := fmt.Sprintf("when audience = %v should return %0.1f", c.audience, c.credits)
		t.Run(name, func(t *testing.T) {
			got := extraCredits(c.audience)

			if c.credits != got {
				t.Errorf("expect %v but got %v", c.credits, got)
			}
		})
	}
}

func TestCalcVolumeCredits(t *testing.T) {
	t.Run("when play type is NOT comedy should return base credits", func(t *testing.T) {
		playType := "tragedy"
		audience := 55

		got := calcVolumeCredits(playType, audience)

		if got != 25.0 {
			t.Errorf("expect %v but got %v", 25.0, got)
		}
	})

	t.Run("when play type is comedy should return credits with extra", func(t *testing.T) {
		playType := "comedy"
		audience := 35

		got := calcVolumeCredits(playType, audience)

		if got != 12.0 {
			t.Errorf("expect %v but got %v", 12.0, got)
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
	plays := []Play{
		{ID: "hamlet", Name: "Hamlet", Type: "tragedy"},
		{ID: "as-like", Name: "As You Like It", Type: "comedy"},
		{ID: "othello", Name: "Othello", Type: "tragedy"},
	}

	bill := statement(inv, plays).Text()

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

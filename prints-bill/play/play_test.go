package play

import (
	"fmt"
	"testing"
)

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

func TestCalcAmountComedy(t *testing.T) {
	cases := []struct {
		audience int
		amount   float64
	}{
		{audience: 0, amount: 30000.0},
		{audience: 1, amount: 30300.0},
		{audience: 2, amount: 30600.0},
		{audience: 19, amount: 35700.0},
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

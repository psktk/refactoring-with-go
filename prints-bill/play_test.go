package main

import (
	"fmt"
	"testing"
)

func TestTragedyAmount(t *testing.T) {
	play := Tragedy{}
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
			got := play.Amount(c.audience)

			if c.amount != got {
				t.Errorf("expect %v but got %v", c.amount, got)
			}
		})
	}
}

func TestComedyAmount(t *testing.T) {
	play := Comedy{}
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
			got := play.Amount(c.audience)

			if c.amount != got {
				t.Errorf("expect %v but got %v", c.amount, got)
			}
		})
	}
}

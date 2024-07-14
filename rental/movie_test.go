package rental

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalcAmountRegular(t *testing.T) {
	cases := []struct {
		daysRented int
		amount     float64
	}{
		{daysRented: 0, amount: 2.0},
		{daysRented: 1, amount: 2.0},
		{daysRented: 2, amount: 2.0},
		{daysRented: 3, amount: 3.5},
		{daysRented: 4, amount: 5.0},
		{daysRented: 5, amount: 6.5},
		{daysRented: 10, amount: 14.0},
	}

	for _, c := range cases {
		got := calcAmountRegular(c.daysRented)
		assert.Equal(t, c.amount, got)
	}
}

func TestCalcAmountNewRelease(t *testing.T) {
	cases := []struct {
		daysRented int
		amount     float64
	}{
		{daysRented: 0, amount: 0.0},
		{daysRented: 1, amount: 3.0},
		{daysRented: 2, amount: 6.0},
		{daysRented: 3, amount: 9.0},
	}

	for _, c := range cases {
		got := calcAmountNewRelease(c.daysRented)
		assert.Equal(t, c.amount, got)
	}
}

func TestCalcAmountChildren(t *testing.T) {
	cases := []struct {
		daysRented int
		amount     float64
	}{
		{daysRented: 0, amount: 1.5},
		{daysRented: 1, amount: 1.5},
		{daysRented: 2, amount: 1.5},
		{daysRented: 3, amount: 1.5},
		{daysRented: 4, amount: 3.0},
		{daysRented: 5, amount: 4.5},
		{daysRented: 6, amount: 6.0},
	}

	for _, c := range cases {
		got := calcAmountChildren(c.daysRented)
		assert.Equal(t, c.amount, got)
	}
}

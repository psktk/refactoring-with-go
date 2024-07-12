package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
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

	got := plainText(bill)
	if exp != got {
		t.Errorf("expect %q but got %q", exp, got)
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

func TestTotalAmount(t *testing.T) {
	products := []Product{
		{Amount: 1.0},
		{Amount: 2.0},
		{Amount: 3.0},
	}

	assert.Equal(t, 6.0, totalAmount(products))
}

func TestTotalCredits(t *testing.T) {
	products := []Product{
		{Type: "tragedy", Audience: 55},
		{Type: "comedy", Audience: 35},
		{Type: "tragedy", Audience: 40},
	}

	assert.Equal(t, 47.0, totalCredits(products))
}

func TestPlainText(t *testing.T) {
	bill := Bill{
		Customer: "Bigco",
		Products: []Product{
			{Name: "Hamlet", Type: "tragedy", Audience: 55, Amount: 65000.0, Credits: 47.0},
			{Name: "As You Like It", Type: "comedy", Audience: 35, Amount: 58000.0, Credits: 0},
			{Name: "Othello", Type: "tragedy", Audience: 40, Amount: 50000.0, Credits: 0},
		},
		TotalAmount:  173000.0,
		TotalCredits: 47.0,
	}

	exp := `Statement for Bigco
  Hamlet: $650.00 (55 seats)
  As You Like It: $580.00 (35 seats)
  Othello: $500.00 (40 seats)
Amount owed is $1730.00
you earned 47 credits
`

	assert.Equal(t, exp, plainText(bill))
}

func TestHTML(t *testing.T) {
	bill := Bill{
		Customer: "Bigco",
		Products: []Product{
			{Name: "Hamlet", Type: "tragedy", Audience: 55, Amount: 65000.0, Credits: 47.0},
			{Name: "As You Like It", Type: "comedy", Audience: 35, Amount: 58000.0, Credits: 0},
			{Name: "Othello", Type: "tragedy", Audience: 40, Amount: 50000.0, Credits: 0},
		},
		TotalAmount:  173000.0,
		TotalCredits: 47.0,
	}

	exp := `<h1>Statement for Bigco</h1>
<table>
    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>
    <tr>
        <td>Hamlet</td>
        <td>55</td>
        <td>$650.00</td>
    </tr>
    <tr>
        <td>As You Like It</td>
        <td>35</td>
        <td>$580.00</td>
    </tr>
    <tr>
        <td>Othello</td>
        <td>40</td>
        <td>$500.00</td>
    </tr>
</table>
<p>Amount owed is <em>$1730.00</em></p>
<p>you earned <em>47</em> credits</p>`

	assert.Equal(t, exp, html(bill))
}

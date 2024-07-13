package main

import (
	"testing"

	"github.com/anuchito/bill/play"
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
	plays := play.Plays{
		"hamlet":  play.NewTragedy("Hamlet"),
		"as-like": play.NewComedy("As You Like It"),
		"othello": play.NewTragedy("Othello"),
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
		{Credits: 12.0},
		{Credits: 14.0},
		{Credits: 21.0},
	}

	assert.Equal(t, 47.0, totalCredits(products))
}

func TestPlainText(t *testing.T) {
	bill := Bill{
		Customer: "Bigco",
		Products: []Product{
			{Name: "Hamlet", Audience: 55, Amount: 65000.0, Credits: 47.0},
			{Name: "As You Like It", Audience: 35, Amount: 58000.0, Credits: 0},
			{Name: "Othello", Audience: 40, Amount: 50000.0, Credits: 0},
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
			{Name: "Hamlet", Audience: 55, Amount: 65000.0, Credits: 47.0},
			{Name: "As You Like It", Audience: 35, Amount: 58000.0, Credits: 0},
			{Name: "Othello", Audience: 40, Amount: 50000.0, Credits: 0},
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

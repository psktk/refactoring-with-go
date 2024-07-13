package main

import (
	"testing"

	"github.com/anuchito/bill/invoice"
	"github.com/anuchito/bill/play"
)

func TestPrintBill(t *testing.T) {
	inv := invoice.Invoice{
		Customer: "Bigco",
		Performances: []invoice.Performance{
			{PlayID: "hamlet", Audience: 55},
			{PlayID: "as-like", Audience: 35},
			{PlayID: "othello", Audience: 40},
		}}
	plays := play.Plays{
		"hamlet":  play.NewTragedy("Hamlet"),
		"as-like": play.NewComedy("As You Like It"),
		"othello": play.NewTragedy("Othello"),
	}

	bill := invoice.Statement(inv, plays)

	exp := `Statement for Bigco
  Hamlet: $650.00 (55 seats)
  As You Like It: $580.00 (35 seats)
  Othello: $500.00 (40 seats)
Amount owed is $1730.00
you earned 47 credits
`

	got := invoice.PlainText(bill)
	if exp != got {
		t.Errorf("expect %q but got %q", exp, got)
	}
}

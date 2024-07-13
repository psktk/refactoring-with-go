package invoice

import (
	"testing"

	"github.com/anuchito/bill/play"
	"github.com/stretchr/testify/assert"
)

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

func TestStatement(t *testing.T) {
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

	bill := Statement(inv, plays)

	exp := `Statement for Bigco
  Hamlet: $650.00 (55 seats)
  As You Like It: $580.00 (35 seats)
  Othello: $500.00 (40 seats)
Amount owed is $1730.00
you earned 47 credits
`

	got := bill.PlainText()
	if exp != got {
		t.Errorf("expect %q but got %q", exp, got)
	}
}

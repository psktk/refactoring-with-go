package main

import (
	"fmt"

	"github.com/anuchito/bill/invoice"
	"github.com/anuchito/bill/play"
)

func main() {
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
	fmt.Println(invoice.PlainText(bill))
	fmt.Println(invoice.HTML(bill))
}

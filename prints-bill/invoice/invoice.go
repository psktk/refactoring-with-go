package invoice

import (
	"github.com/anuchito/bill/play"
)

type Performance struct {
	PlayID   string `json:"playID"`
	Audience int    `json:"audience"`
}

type Invoice struct {
	Customer     string        `json:"customer"`
	Performances []Performance `json:"performances"`
}

func totalAmount(products []Product) (sum float64) {
	for _, p := range products {
		sum += p.Amount
	}
	return
}

func totalCredits(products []Product) (sum float64) {
	for _, p := range products {
		sum += p.Credits
	}
	return
}

func Statement(invoice Invoice, plays play.Plays) Bill {
	bill := Bill{Customer: invoice.Customer}
	products := []Product{}

	for _, perf := range invoice.Performances {
		play := plays[perf.PlayID]
		products = append(products, Product{
			Name:     play.Name(),
			Audience: perf.Audience,
			Amount:   play.Amount(perf.Audience),
			Credits:  play.Credits(perf.Audience),
		})
	}

	bill.Products = products
	bill.TotalAmount = totalAmount(products)
	bill.TotalCredits = totalCredits(products)
	return bill
}

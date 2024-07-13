package invoice

import (
	"fmt"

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

type Bill struct {
	Customer     string
	Products     []Product
	TotalAmount  float64
	TotalCredits float64
}

type Product struct {
	Name     string
	Audience int
	Amount   float64
	Credits  float64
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

func PlainText(bill Bill) string {
	result := fmt.Sprintf("Statement for %s\n", bill.Customer)

	for _, p := range bill.Products {
		result += fmt.Sprintf("  %s: $%.2f (%d seats)\n", p.Name, p.Amount/100, p.Audience)
	}

	result += fmt.Sprintf("Amount owed is $%.2f\n", totalAmount(bill.Products)/100)
	result += fmt.Sprintf("you earned %.0f credits\n", totalCredits(bill.Products))

	return result
}

func HTML(bill Bill) string {
	result := fmt.Sprintf(`<h1>Statement for %s</h1>`, bill.Customer) + "\n"
	result += `<table>
    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>` + "\n"

	for _, p := range bill.Products {
		result += fmt.Sprintf(`    <tr>
        <td>%s</td>
        <td>%d</td>
        <td>$%.2f</td>
    </tr>`, p.Name, p.Audience, p.Amount/100) + "\n"
	}

	result += fmt.Sprintln("</table>")
	result += fmt.Sprintf(`<p>Amount owed is <em>$%.2f</em></p>`, bill.TotalAmount/100) + "\n"
	result += fmt.Sprintf(`<p>you earned <em>%.0f</em> credits</p>`, bill.TotalCredits)

	return result
}

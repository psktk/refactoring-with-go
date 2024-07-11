package main

import (
	"fmt"
)

type Performance struct {
	PlayID   string `json:"playID"`
	Audience int    `json:"audience"`
}

type Invoice struct {
	Customer     string        `json:"customer"`
	Performances []Performance `json:"performances"`
}

func getPlay(plays []Play, id string) Play {
	for _, p := range plays {
		if p.ID() == id {
			return p
		}
	}
	return nil
}

func totalAmount(invoice Invoice, plays []Play) (total float64) {
	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		total += play.Amount(perf.Audience)
	}
	return
}

func totalCredits(invoice Invoice, plays []Play) (total float64) {
	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		total += play.VolumeCredits(perf.Audience)
	}
	return
}

type Bill struct {
	Customer     string
	Products     []Product
	TotalAmount  float64
	TotalCredits float64
}

type Product struct {
	Name  string
	Seats int
	Cost  float64
}

func (p Product) PlainText() string {
	return fmt.Sprintf("  %s: $%.2f (%d seats)\n", p.Name, p.Cost, p.Seats)
}

func (p Product) HTML() string {
	return fmt.Sprintf(`    <tr>
        <td>%s</td>
        <td>%d</td>
        <td>$%.2f</td>
    </tr>`, p.Name, p.Seats, p.Cost)
}

func (b Bill) PlainText() string {
	result := fmt.Sprintf("Statement for %s\n", b.Customer)

	for _, p := range b.Products {
		result += p.PlainText()
	}

	result += fmt.Sprintf("Amount owed is $%.2f\n", b.TotalAmount)
	result += fmt.Sprintf("you earned %.0f credits\n", b.TotalCredits)

	return result
}

func (b Bill) HTML() string {
	result := fmt.Sprintf(`<h1>Statement for %s</h1>`, b.Customer) + "\n"
	result += `<table>
    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>` + "\n"

	for _, p := range b.Products {
		result += p.HTML() + "\n"
	}

	result += fmt.Sprintln("</table>")
	result += fmt.Sprintf(`<p>Amount owed is <em>$%.2f</em></p>`, b.TotalAmount) + "\n"
	result += fmt.Sprintf(`<p>you earned <em>%.0f</em> credits</p>`, b.TotalCredits)

	return result
}

func statement(invoice Invoice, plays []Play) (bill Bill) {
	bill.Customer = invoice.Customer

	products := []Product{}
	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		products = append(products, Product{
			Name:  play.Name(),
			Seats: perf.Audience,
			Cost:  play.Amount(perf.Audience) / 100,
		})
	}

	bill.Products = products
	bill.TotalAmount = totalAmount(invoice, plays) / 100
	bill.TotalCredits = totalCredits(invoice, plays)
	return
}

func main() {
	inv := Invoice{
		Customer: "Bigco",
		Performances: []Performance{
			{PlayID: "hamlet", Audience: 55},
			{PlayID: "as-like", Audience: 35},
			{PlayID: "othello", Audience: 40},
		}}
	plays := []Play{
		Tragedy{id: "hamlet", name: "Hamlet"},
		Comedy{id: "as-like", name: "As You Like It"},
		Tragedy{id: "othello", name: "Othello"},
	}

	bill := statement(inv, plays)
	fmt.Println(bill.PlainText())
	fmt.Println(bill.HTML())
}

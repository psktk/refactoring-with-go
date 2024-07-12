package main

import (
	"fmt"
	"math"
)

type Plays map[string]Play

type Play interface {
	Name() string
	Amount(audience int) float64
	Credits(audience int) float64
}

type Tragedy struct {
	name string
}

func (t Tragedy) Name() string { return t.name }

func (t Tragedy) Amount(audience int) float64 {
	return calcAmountTragedy(audience)
}

func (t Tragedy) Credits(audience int) float64 {
	return baseCredits(audience)
}

type Comedy struct {
	name string
}

func (c Comedy) Name() string { return c.name }

func (c Comedy) Amount(audience int) float64 {
	return calcAmountComedy(audience)
}

func (c Comedy) Credits(audience int) float64 {
	return baseCredits(audience) + extraCredits(audience)
}

type Performance struct {
	PlayID   string `json:"playID"`
	Audience int    `json:"audience"`
}

type Invoice struct {
	Customer     string        `json:"customer"`
	Performances []Performance `json:"performances"`
}

func calcAmountTragedy(audience int) float64 {
	amount := 40000.0
	if audience > 30 {
		amount += 1000 * (float64(audience - 30))
	}
	return amount
}

func calcAmountComedy(audience int) float64 {
	amount := 30000.0
	if audience > 20 {
		amount += 10000 + 500*(float64(audience-20))
	}
	amount += 300 * float64(audience)
	return amount
}

func calcAmount(playType string, audience int) float64 {
	amount := 0.0

	switch playType {
	case "tragedy":
		amount = calcAmountTragedy(audience)
	case "comedy":
		amount = calcAmountComedy(audience)
	default:
		panic(fmt.Sprintf("unknown type: %s", playType))
	}

	return amount
}

func baseCredits(audience int) float64 {
	return math.Max(float64(audience-30), 0)
}

func extraCredits(audience int) float64 {
	return float64(audience / 5)
}

func calcCredits(playType string, audience int) float64 {
	credits := baseCredits(audience)

	if playType == "comedy" {
		credits += extraCredits(audience)
	}

	return credits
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

func plainText(bill Bill) string {
	result := fmt.Sprintf("Statement for %s\n", bill.Customer)

	for _, p := range bill.Products {
		result += fmt.Sprintf("  %s: $%.2f (%d seats)\n", p.Name, p.Amount/100, p.Audience)
	}

	result += fmt.Sprintf("Amount owed is $%.2f\n", totalAmount(bill.Products)/100)
	result += fmt.Sprintf("you earned %.0f credits\n", totalCredits(bill.Products))

	return result
}

func html(bill Bill) string {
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

func statement(invoice Invoice, plays Plays) Bill {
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

func main() {
	inv := Invoice{
		Customer: "Bigco",
		Performances: []Performance{
			{PlayID: "hamlet", Audience: 55},
			{PlayID: "as-like", Audience: 35},
			{PlayID: "othello", Audience: 40},
		}}
	plays := Plays{
		"hamlet":  Tragedy{name: "Hamlet"},
		"as-like": Comedy{name: "As You Like It"},
		"othello": Tragedy{name: "Othello"},
	}

	bill := statement(inv, plays)
	fmt.Println(plainText(bill))
	fmt.Println(html(bill))
}

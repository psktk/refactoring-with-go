package main

import (
	"fmt"
	"math"
)

type Play interface {
	ID() string
	Name() string
	Amount(audience int) float64
	VolumeCredits(audience int) float64
}

type Tragedy struct {
	id   string
	name string
}

func (t Tragedy) ID() string { return t.id }

func (t Tragedy) Name() string { return t.name }

func (t Tragedy) Amount(audience int) (a float64) {
	a = 40000
	if audience > 30 {
		a += 1000 * (float64(audience - 30))
	}
	return
}

func (t Tragedy) VolumeCredits(audience int) float64 {
	return baseCredits(audience)
}

type Comedy struct {
	id   string
	name string
}

func (c Comedy) ID() string { return c.id }

func (c Comedy) Name() string { return c.name }

func (c Comedy) Amount(audience int) (a float64) {
	a = 30000
	if audience > 20 {
		a += 10000 + 500*(float64(audience-20))
	}
	a += 300 * float64(audience)
	return
}

func (c Comedy) VolumeCredits(audience int) float64 {
	return baseCredits(audience) + float64(audience/5)
}

type Performance struct {
	PlayID   string `json:"playID"`
	Audience int    `json:"audience"`
}

type Invoice struct {
	Customer     string        `json:"customer"`
	Performances []Performance `json:"performances"`
}

func baseCredits(audience int) float64 {
	return math.Max(float64(audience-30), 0)
}

func getPlay(plays []Play, id string) Play {
	for _, p := range plays {
		if p.ID() == id {
			return p
		}
	}
	return nil
}

func totalAmount(invoice Invoice, plays []Play) (totalAmount float64) {
	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		totalAmount += play.Amount(perf.Audience)
	}
	return
}

func totalCredits(invoice Invoice, plays []Play) (volumeCredits float64) {
	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		volumeCredits += play.VolumeCredits(perf.Audience)
	}
	return
}

func statement(invoice Invoice, plays []Play) string {
	result := fmt.Sprintf("Statement for %s\n", invoice.Customer)

	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		thisAmount := play.Amount(perf.Audience)

		// print line for this order
		result += fmt.Sprintf("  %s: $%.2f (%d seats)\n", play.Name(), thisAmount/100, perf.Audience)
	}
	result += fmt.Sprintf("Amount owed is $%.2f\n", totalAmount(invoice, plays)/100)
	result += fmt.Sprintf("you earned %.0f credits\n", totalCredits(invoice, plays))
	return result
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
	fmt.Println(bill)
}

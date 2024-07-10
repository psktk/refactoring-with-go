package main

import (
	"fmt"
	"math"

	"github.com/anuchito/bill/report"
)

type Play struct {
	ID   string
	Name string
	Type string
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
	switch playType {
	case "tragedy":
		return calcAmountTragedy(audience)
	case "comedy":
		return calcAmountComedy(audience)
	default:
		panic(fmt.Sprintf("unknown type: %s", playType))
	}
}

func baseCredits(audience int) float64 {
	return math.Max(float64(audience-30), 0)
}

func extraCredits(audience int) float64 {
	return float64(audience / 5)
}

func calcVolumeCredits(playType string, audience int) float64 {
	credits := baseCredits(audience)

	if playType == "comedy" {
		credits += extraCredits(audience)
	}

	return credits
}

func getPlay(plays []Play, id string) Play {
	for _, play := range plays {
		if play.ID == id {
			return play
		}
	}
	return Play{}
}

func statement(invoice Invoice, plays []Play) string {
	var r report.R

	totalAmount := 0.0
	volumeCredits := 0.0
	result := fmt.Sprintf("Statement for %s\n", invoice.Customer)
	r.Customer = invoice.Customer

	for _, perf := range invoice.Performances {
		play := getPlay(plays, perf.PlayID)
		thisAmount := calcAmount(play.Type, perf.Audience)

		// add volume credits
		volumeCredits += calcVolumeCredits(play.Type, perf.Audience)

		// print line for this order
		result += fmt.Sprintf("  %s: $%.2f (%d seats)\n", play.Name, thisAmount/100, perf.Audience)
		r.Plays = append(r.Plays, report.Play{
			Name:  play.Name,
			Seats: perf.Audience,
			Cost:  thisAmount / 100,
		})
		totalAmount += thisAmount
	}
	result += fmt.Sprintf("Amount owed is $%.2f\n", totalAmount/100)
	result += fmt.Sprintf("you earned %.0f credits\n", volumeCredits)
	r.TotalAmount = totalAmount / 100
	r.VolumeCredits = volumeCredits
	fmt.Println(r.HTML())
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
		{ID: "hamlet", Name: "Hamlet", Type: "tragedy"},
		{ID: "as-like", Name: "As You Like It", Type: "comedy"},
		{ID: "othello", Name: "Othello", Type: "tragedy"},
	}

	bill := statement(inv, plays)
	fmt.Println(bill)
}

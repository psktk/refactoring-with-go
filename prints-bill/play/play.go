package play

import "math"

type Plays map[string]Play

type Play interface {
	Name() string
	Amount(audience int) float64
	Credits(audience int) float64
}

type Tragedy struct {
	name string
}

func NewTragedy(name string) Tragedy {
	return Tragedy{name: name}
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

func NewComedy(name string) Comedy {
	return Comedy{name: name}
}

func (c Comedy) Name() string { return c.name }

func (c Comedy) Amount(audience int) float64 {
	return calcAmountComedy(audience)
}

func (c Comedy) Credits(audience int) float64 {
	return baseCredits(audience) + extraCredits(audience)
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

func baseCredits(audience int) float64 {
	return math.Max(float64(audience-30), 0)
}

func extraCredits(audience int) float64 {
	return float64(audience / 5)
}

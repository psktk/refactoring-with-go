package main

import "math"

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
	return baseCredits(audience) + extraCredits(audience)
}

func baseCredits(audience int) float64 {
	return math.Max(float64(audience-30), 0)
}

func extraCredits(audience int) float64 {
	return float64(audience / 5)
}

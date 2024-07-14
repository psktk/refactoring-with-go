package movie

type Movie interface {
	Title() string
	Amount(daysRented int) float64
	RenterPoints(daysRented int) int
}

func calcAmountRegular(daysRented int) float64 {
	amount := 2.0
	if daysRented > 2 {
		amount += float64(daysRented-2) * 1.5
	}
	return amount
}

func calcAmountNewRelease(daysRented int) float64 {
	return float64(daysRented) * 3.0
}

func calcAmountChildren(daysRented int) float64 {
	amount := 1.5
	if daysRented > 3 {
		amount += float64(daysRented-3) * 1.5
	}
	return amount
}

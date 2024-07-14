package rental

type Rental struct {
	movie      *Movie
	daysRented int
}

func NewRental(movie *Movie, daysRented int) (r *Rental) {
	r = &Rental{}
	r.movie = movie
	r.daysRented = daysRented
	return
}
func (r *Rental) DaysRented() int {
	return r.daysRented
}
func (r *Rental) Movie() *Movie {
	return r.movie
}

func calcAmount(rental *Rental) float64 {
	amount := 0.0
	switch rental.Movie().PriceCode() {
	case REGULAR:
		amount += calcAmountRegular(rental.DaysRented())
	case NEW_RELEASE:
		amount += calcAmountNewRelease(rental.DaysRented())
	case CHILDRENS:
		amount += calcAmountChildren(rental.DaysRented())
	}

	return amount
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

func calcRenterPoints(rental *Rental) int {
	points := 1
	if rental.Movie().PriceCode() == NEW_RELEASE && rental.DaysRented() > 1 {
		points++
	}
	return points
}

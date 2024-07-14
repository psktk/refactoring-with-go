package rental

type Rental struct {
	movie      Movie
	daysRented int
}

func NewRental(movie Movie, daysRented int) (r *Rental) {
	r = &Rental{}
	r.movie = movie
	r.daysRented = daysRented
	return
}
func (r *Rental) DaysRented() int {
	return r.daysRented
}
func (r *Rental) Movie() Movie {
	return r.movie
}

func calcAmount(rental *Rental) float64 {
	return rental.Movie().Amount(rental.daysRented)
}

func calcRenterPoints(rental *Rental) int {
	points := 1
	points += extraPoints(rental)
	return points
}

func extraPoints(rental *Rental) (points int) {
	switch rental.Movie().(type) {
	case NewRelease:
		if rental.DaysRented() > 1 {
			points++
		}
	}
	return
}

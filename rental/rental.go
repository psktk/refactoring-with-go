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
	return rental.Movie().Amount(rental.DaysRented())
}

func calcRenterPoints(rental *Rental) int {
	return rental.Movie().RenterPoints(rental.DaysRented())
}

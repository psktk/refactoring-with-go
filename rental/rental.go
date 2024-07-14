package rental

import "github.com/anuchito/rental/movie"

type Rental struct {
	movie      movie.Movie
	daysRented int
}

func NewRental(movie movie.Movie, daysRented int) (r *Rental) {
	r = &Rental{}
	r.movie = movie
	r.daysRented = daysRented
	return
}
func (r *Rental) DaysRented() int {
	return r.daysRented
}
func (r *Rental) Movie() movie.Movie {
	return r.movie
}

func (r *Rental) Amount() float64 {
	return r.Movie().Amount(r.DaysRented())
}

func (r *Rental) RenterPoints() int {
	return r.Movie().RenterPoints(r.DaysRented())
}

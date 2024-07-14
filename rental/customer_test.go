package rental

import "testing"

func TestCustomer(t *testing.T) {
	c := NewCustomer("AnuchitO")
	c.rentals = append(c.rentals, NewRental(NewRegular("Kingsman"), 2))
	c.rentals = append(c.rentals, NewRental(NewRegular("Iron Man"), 3))
	c.rentals = append(c.rentals, NewRental(NewNewRelease("The Avengers"), 1))
	c.rentals = append(c.rentals, NewRental(NewNewRelease("Shang-chi"), 2))
	c.rentals = append(c.rentals, NewRental(NewChildren("Ant-Man"), 3))
	c.rentals = append(c.rentals, NewRental(NewChildren("The Batman"), 4))

	want := `Rental Record for AnuchitO
	Kingsman	2.0
	Iron Man	3.5
	The Avengers	3.0
	Shang-chi	6.0
	Ant-Man	1.5
	The Batman	3.0
Amount owed is 19.0
You earned 7 frequent renter points`

	if want != c.Statement() {
		t.Errorf("Expect \n%v\n, got \n%v", want, c.Statement())
	}
}

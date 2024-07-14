package rental

import "github.com/anuchito/rental/bill"

type Customer struct {
	name    string
	rentals []*Rental
}

func NewCustomer(name string) (c *Customer) {
	c = &Customer{}
	c.rentals = make([]*Rental, 0)
	c.name = name
	return
}
func (c *Customer) AddRental(arg *Rental) {
	c.rentals = append(c.rentals, arg)
}
func (c *Customer) Name() string {
	return c.name
}
func (c *Customer) Statement() string {
	b := bill.NewBill(c.Name())

	for _, rental := range c.rentals {
		b.AddItem(
			rental.Movie().Title(),
			rental.Amount(),
			rental.RenterPoints(),
		)
	}

	return b.PlainText()
}

func (c *Customer) StatementHTML() string {
	b := bill.NewBill(c.Name())

	for _, rental := range c.rentals {
		b.AddItem(
			rental.Movie().Title(),
			rental.Amount(),
			rental.RenterPoints(),
		)
	}

	return b.HTML()
}

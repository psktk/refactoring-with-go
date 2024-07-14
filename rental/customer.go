package rental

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
	bill := NewBill(c.Name())

	for _, rental := range c.rentals {
		bill.AddItem(
			rental.Movie().Title(),
			calcAmount(rental),
			calcRenterPoints(rental),
		)
	}

	bill.TotalAmount = totalAmount(bill.Items)
	bill.TotalPoints = totalPoints(bill.Items)

	return plainText(*bill)
}

func totalAmount(items []BillItem) (total float64) {
	for _, item := range items {
		total += item.Amount
	}
	return
}

func totalPoints(items []BillItem) (total int) {
	for _, item := range items {
		total += item.Points
	}
	return
}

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
func (c *Customer) GetName() string {
	return c.name
}
func (c *Customer) Statement() string {
	bill := Bill{CustomerName: c.GetName()}

	for _, rental := range c.rentals {
		bill.Items = append(bill.Items, BillItem{
			MovieTitle: rental.Movie().Title(),
			Amount:     calcAmount(rental),
			Points:     calcRenterPoints(rental),
		})
	}

	bill.TotalAmount = totalAmount(bill.Items)
	bill.TotalPoints = totalPoints(bill.Items)

	return plainText(bill)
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

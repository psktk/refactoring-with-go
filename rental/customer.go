package rental

import "fmt"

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
			Points:     calcEachRenterPoints(rental),
		})
	}

	bill.TotalAmount = totalAmount(bill.Items)
	bill.TotalPoints = totalPoints(bill.Items)

	return plainText(bill)
}

func plainText(bill Bill) string {
	result := fmt.Sprintf("%v%v%v", "Rental Record for ", bill.CustomerName, "\n")

	for _, item := range bill.Items {
		result += fmt.Sprintf("%v%v%v%.1f%v", "\t", item.MovieTitle, "\t", item.Amount, "\n")
	}

	result += fmt.Sprintf("%v%.1f%v", "Amount owed is ", bill.TotalAmount, "\n")
	result += fmt.Sprintf("%v%v%v", "You earned ", bill.TotalPoints, " frequent renter points")

	return result
}

func calcAmount(rental *Rental) float64 {
	amount := 0.0
	switch rental.Movie().PriceCode() {
	case REGULAR:
		amount += 2
		if rental.DaysRented() > 2 {
			amount += float64(rental.DaysRented()-2) * 1.5
		}
	case NEW_RELEASE:
		amount += float64(rental.DaysRented()) * 3.0
	case CHILDRENS:
		amount += 1.5
		if rental.DaysRented() > 3 {
			amount += float64(rental.DaysRented()-3) * 1.5
		}
	}

	return amount
}

func calcEachRenterPoints(each *Rental) int {
	points := 1
	if each.Movie().PriceCode() == NEW_RELEASE && each.DaysRented() > 1 {
		points++
	}
	return points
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

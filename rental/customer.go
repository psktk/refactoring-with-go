package rental

import "fmt"

type Customer struct {
	_name    string
	_rentals []*Rental
}

func NewCustomer(name string) (rcvr *Customer) {
	rcvr = &Customer{}
	rcvr._rentals = make([]*Rental, 0)
	rcvr._name = name
	return
}
func (rcvr *Customer) AddRental(arg *Rental) {
	rcvr._rentals = append(rcvr._rentals, arg)
}
func (rcvr *Customer) GetName() string {
	return rcvr._name
}
func (rcvr *Customer) Statement() string {
	bill := Bill{CustomerName: rcvr.GetName()}

	for _, rental := range rcvr._rentals {
		bill.Items = append(bill.Items, BillItem{
			MovieTitle: rental.GetMovie().GetTitle(),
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
	switch rental.GetMovie().GetPriceCode() {
	case REGULAR:
		amount += 2
		if rental.GetDaysRented() > 2 {
			amount += float64(rental.GetDaysRented()-2) * 1.5
		}
	case NEW_RELEASE:
		amount += float64(rental.GetDaysRented()) * 3.0
	case CHILDRENS:
		amount += 1.5
		if rental.GetDaysRented() > 3 {
			amount += float64(rental.GetDaysRented()-3) * 1.5
		}
	}

	return amount
}

func calcEachRenterPoints(each *Rental) int {
	points := 1
	if each.GetMovie().GetPriceCode() == NEW_RELEASE && each.GetDaysRented() > 1 {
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

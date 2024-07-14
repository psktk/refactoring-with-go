package rental

import "fmt"

type BillItem struct {
	MovieTitle string
	Amount     float64
	Points     int
}

type Bill struct {
	CustomerName string
	Items        []BillItem
	TotalAmount  float64
	TotalPoints  int
}

func NewBill(name string) *Bill {
	return &Bill{CustomerName: name, Items: []BillItem{}}
}

func (b *Bill) AddItem(movieTitle string, amount float64, points int) {
	item := BillItem{MovieTitle: movieTitle, Amount: amount, Points: points}
	b.Items = append(b.Items, item)
	b.TotalAmount += amount
	b.TotalPoints += points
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

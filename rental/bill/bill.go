package bill

import "fmt"

type BillItem struct {
	MovieTitle string
	Amount     float64
	Points     int
}

type Bill struct {
	CustomerName string
	Items        []BillItem
	totalAmount  float64
	totalPoints  int
}

func NewBill(name string) *Bill {
	return &Bill{CustomerName: name, Items: []BillItem{}}
}

func (b *Bill) AddItem(movieTitle string, amount float64, points int) {
	item := BillItem{MovieTitle: movieTitle, Amount: amount, Points: points}
	b.Items = append(b.Items, item)
	b.totalAmount += amount
	b.totalPoints += points
}

func (b *Bill) PlainText() string {
	result := fmt.Sprintf("%v%v%v", "Rental Record for ", b.CustomerName, "\n")

	for _, item := range b.Items {
		result += fmt.Sprintf("%v%v%v%.1f%v", "\t", item.MovieTitle, "\t", item.Amount, "\n")
	}

	result += fmt.Sprintf("%v%.1f%v", "Amount owed is ", b.totalAmount, "\n")
	result += fmt.Sprintf("%v%v%v", "You earned ", b.totalPoints, " frequent renter points")

	return result
}

func (b *Bill) HTML() string {
	result := fmt.Sprintf("%v%v%v", "<h1>Rental Record for <em>", b.CustomerName, "</em></h1>\n")
	result += "<table>\n"

	for _, item := range b.Items {
		result += fmt.Sprintf("%v%v%v%.1f%v", "  <tr><td>", item.MovieTitle, "</td><td>", item.Amount, "</td></tr>\n")
	}

	result += "</table>\n"
	result += fmt.Sprintf("%v%.1f%v", "<p>Amount owed is <em>", b.totalAmount, "</em></p>\n")
	result += fmt.Sprintf("%v%v%v", "<p>You earned <em>", b.totalPoints, "</em> frequent renter points</p>")

	return result
}

package bill

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddItem(t *testing.T) {
	bill := NewBill("AnuchitO")
	bill.AddItem("Kingsman", 2.0, 1)

	assert.Len(t, bill.Items, 1)
	assert.Equal(t, 2.0, bill.totalAmount)
	assert.Equal(t, 1, bill.totalPoints)
}

func TestPlainText(t *testing.T) {
	bill := Bill{
		CustomerName: "AnuchitO",
		Items: []BillItem{
			{MovieTitle: "Kingsman", Amount: 2.0},
			{MovieTitle: "Iron Man", Amount: 3.5},
			{MovieTitle: "The Avengers", Amount: 3.0},
			{MovieTitle: "Shang-chi", Amount: 6.0},
			{MovieTitle: "Ant-Man", Amount: 1.5},
			{MovieTitle: "The Batman", Amount: 3.0},
		},
		totalAmount: 19.0,
		totalPoints: 7,
	}

	want := `Rental Record for AnuchitO
	Kingsman	2.0
	Iron Man	3.5
	The Avengers	3.0
	Shang-chi	6.0
	Ant-Man	1.5
	The Batman	3.0
Amount owed is 19.0
You earned 7 frequent renter points`

	got := bill.PlainText()
	if want != got {
		t.Errorf("Expect \n%v\n, got \n%v", want, got)
	}
}

func TestHTML(t *testing.T) {
	bill := Bill{
		CustomerName: "AnuchitO",
		Items: []BillItem{
			{MovieTitle: "Kingsman", Amount: 3.5},
			{MovieTitle: "Iron Man", Amount: 2.5},
		},
		totalAmount: 6.0,
		totalPoints: 2,
	}

	want := `<h1>Rental Record for <em>AnuchitO</em></h1>
<table>
  <tr><td>Kingsman</td><td>3.5</td></tr>
  <tr><td>Iron Man</td><td>2.5</td></tr>
</table>
<p>Amount owed is <em>6.0</em></p>
<p>You earned <em>2</em> frequent renter points</p>`

	got := bill.HTML()
	if want != got {
		t.Errorf("Expect \n%v\n, got \n%v", want, got)
	}
}

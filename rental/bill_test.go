package rental

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddItem(t *testing.T) {
	bill := NewBill("AnuchitO")
	bill.AddItem("Kingsman", 2.0, 1)

	assert.Len(t, bill.Items, 1)
	assert.Equal(t, 2.0, bill.TotalAmount)
	assert.Equal(t, 1, bill.TotalPoints)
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
		TotalAmount: 19.0,
		TotalPoints: 7,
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

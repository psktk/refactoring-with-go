package invoice

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTotalAmount(t *testing.T) {
	products := []Product{
		{Amount: 1.0},
		{Amount: 2.0},
		{Amount: 3.0},
	}

	assert.Equal(t, 6.0, totalAmount(products))
}

func TestTotalCredits(t *testing.T) {
	products := []Product{
		{Credits: 12.0},
		{Credits: 14.0},
		{Credits: 21.0},
	}

	assert.Equal(t, 47.0, totalCredits(products))
}

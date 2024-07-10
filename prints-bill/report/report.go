package report

import "fmt"

type R struct {
	Customer      string
	Plays         []Play
	TotalAmount   float64
	VolumeCredits float64
}

type Play struct {
	Name  string
	Seats int
	Cost  float64
}

func (p Play) Text() string {
	return fmt.Sprintf("  %s: $%.2f (%d seats)\n", p.Name, p.Cost, p.Seats)
}

func (p Play) HTMLTableRow() string {
	return fmt.Sprintf(`    <tr>
        <td>%s</td>
        <td>%d</td>
        <td>$%.2f</td>
    </tr>`, p.Name, p.Seats, p.Cost) + "\n"
}

func htmlCustomer(customer string) string {
	return fmt.Sprintf(`<h1>Statement for %s</h1>`, customer)
}

func htmlHeader() string {
	return `    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>`
}

func htmlTotalAmount(amount float64) string {
	return fmt.Sprintf(`<p>Amount owed is <em>$%.2f</em></p>`, amount)
}

func htmlVolumeCredits(credits float64) string {
	return fmt.Sprintf(`<p>you earned <em>%.0f</em> credits</p>`, credits)
}

func (r R) HTML() string {
	result := htmlCustomer(r.Customer) + "\n"
	result += `<table>` + "\n" + htmlHeader() + "\n"

	for _, play := range r.Plays {
		result += play.HTMLTableRow()
	}

	result += `</table>` + "\n" + htmlTotalAmount(r.TotalAmount) + "\n" +
		htmlVolumeCredits(r.VolumeCredits)

	return result
}

func (r R) Text() string {
	result := fmt.Sprintf("Statement for %s\n", r.Customer)

	for _, play := range r.Plays {
		result += play.Text()
	}

	result += fmt.Sprintf("Amount owed is $%.2f\n", r.TotalAmount)
	result += fmt.Sprintf("you earned %.0f credits\n", r.VolumeCredits)

	return result
}

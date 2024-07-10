package report

import (
	"testing"
)

func TestPlayHTMLTableRow(t *testing.T) {
	p := Play{Name: "Hamlet", Seats: 55, Cost: 650.00}

	got := p.HTMLTableRow()
	want := `    <tr>
        <td>Hamlet</td>
        <td>55</td>
        <td>$650.00</td>
    </tr>` + "\n"

	if want != got {
		t.Errorf("expect %q but got %q", want, got)
	}
}

func TestHTMLCustomer(t *testing.T) {
	got := htmlCustomer("Bigco")
	want := `<h1>Statement for Bigco</h1>`

	if want != got {
		t.Errorf("expect %q but got %q", want, got)
	}
}

func TestHTMLHeader(t *testing.T) {
	got := htmlHeader()
	want := `    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>`

	if want != got {
		t.Errorf("expect %q but got %q", want, got)
	}
}

func TestHTMLTotalAmount(t *testing.T) {
	got := htmlTotalAmount(1730.00)
	want := `<p>Amount owed is <em>$1730.00</em></p>`

	if want != got {
		t.Errorf("expect %q but got %q", want, got)
	}
}

func TestHTMLVolumeCredits(t *testing.T) {
	got := htmlVolumeCredits(47.00)
	want := `<p>you earned <em>47</em> credits</p>`

	if want != got {
		t.Errorf("expect %q but got %q", want, got)
	}
}

func TestHTML(t *testing.T) {
	r := R{
		Customer: "Bigco",
		Plays: []Play{
			{Name: "Hamlet", Seats: 55, Cost: 650.00},
			{Name: "As You Like It", Seats: 35, Cost: 580.00},
			{Name: "Othello", Seats: 40, Cost: 500.00},
		},
		TotalAmount:   1730.00,
		VolumeCredits: 47,
	}

	exp := `<h1>Statement for Bigco</h1>
<table>
    <tr>
        <th>Play</th>
        <th>Seats</th>
        <th>Cost</th>
    </tr>
    <tr>
        <td>Hamlet</td>
        <td>55</td>
        <td>$650.00</td>
    </tr>
    <tr>
        <td>As You Like It</td>
        <td>35</td>
        <td>$580.00</td>
    </tr>
    <tr>
        <td>Othello</td>
        <td>40</td>
        <td>$500.00</td>
    </tr>
</table>
<p>Amount owed is <em>$1730.00</em></p>
<p>you earned <em>47</em> credits</p>`

	if exp != r.HTML() {
		t.Errorf("expect %q but got %q", exp, r.HTML())
	}
}

func TestText(t *testing.T) {
	r := R{
		Customer: "Bigco",
		Plays: []Play{
			{Name: "Hamlet", Seats: 55, Cost: 650.00},
			{Name: "As You Like It", Seats: 35, Cost: 580.00},
			{Name: "Othello", Seats: 40, Cost: 500.00},
		},
		TotalAmount:   1730.00,
		VolumeCredits: 47,
	}

	exp := `Statement for Bigco
  Hamlet: $650.00 (55 seats)
  As You Like It: $580.00 (35 seats)
  Othello: $500.00 (40 seats)
Amount owed is $1730.00
you earned 47 credits
`

	if exp != r.Text() {
		t.Errorf("expect %q but got %q", exp, r.Text())
	}
}

package handlers

import (
	"crm/db"
	"html/template"
	"net/http"
)

type Shipment struct {
	TrackingID  string
	Customer    string
	Source      string
	Destination string
	Status      string
}

type TopCustomer struct {
	Name    string
	Count   int
	Percent int
}

type HomeData struct {
	Shipments       []Shipment
	Total           int
	Delivered       int
	InTransit       int
	Pending         int
	TopCustomers    []TopCustomer
	UniqueCustomers int
}

func Home(w http.ResponseWriter, r *http.Request) {

	rows, err := db.DB.Query("SELECT tracking_id, customer, source, destination, status FROM shipments ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var data HomeData

	for rows.Next() {
		var s Shipment
		err := rows.Scan(&s.TrackingID, &s.Customer, &s.Source, &s.Destination, &s.Status)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data.Shipments = append(data.Shipments, s)
		data.Total++

		switch s.Status {
		case "Delivered":
			data.Delivered++
		case "In Transit":
			data.InTransit++
		case "Pending":
			data.Pending++
		}
	}

	custRows, err := db.DB.Query(`
		SELECT customer, COUNT(*) AS cnt
		FROM shipments
		GROUP BY customer
		ORDER BY cnt DESC
		LIMIT 5
	`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer custRows.Close()

	var top []TopCustomer
	maxCount := 0

	for custRows.Next() {
		var c TopCustomer
		if err := custRows.Scan(&c.Name, &c.Count); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if c.Count > maxCount {
			maxCount = c.Count
		}
		top = append(top, c)
	}

	for i := range top {
		if maxCount > 0 {
			top[i].Percent = top[i].Count * 100 / maxCount
		}
	}
	data.TopCustomers = top

	if err := db.DB.QueryRow("SELECT COUNT(DISTINCT customer) FROM shipments").Scan(&data.UniqueCustomers); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	t := template.Must(template.ParseFiles("templates/home.html"))
	t.Execute(w, data)
}

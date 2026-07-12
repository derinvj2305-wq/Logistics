package handlers

import (
	"crm/db"
	"database/sql"
	"html/template"
	"net/http"
)

func AddShipmentPage(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {
		AddShipment(w, r)
		return
	}

	t := template.Must(template.ParseFiles("templates/add_shipment.html"))
	t.Execute(w, nil)
}

func AddShipment(w http.ResponseWriter, r *http.Request) {

	trackingID := r.FormValue("tracking_id")
	customer := r.FormValue("customer")
	source := r.FormValue("source")
	destination := r.FormValue("destination")
	status := r.FormValue("status")

	_, err := db.DB.Exec(
		"INSERT INTO shipments(tracking_id, customer, source, destination, status) VALUES($1,$2,$3,$4,$5)",
		trackingID, customer, source, destination, status,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

type ShipmentsPageData struct {
	Shipments []Shipment
	Query     string
}

func ShipmentsPage(w http.ResponseWriter, r *http.Request) {

	search := r.URL.Query().Get("q")

	var rows *sql.Rows
	var err error

	if search != "" {
		rows, err = db.DB.Query(`
			SELECT tracking_id, customer, source, destination, status
			FROM shipments
			WHERE tracking_id ILIKE $1 OR customer ILIKE $1 OR source ILIKE $1 OR destination ILIKE $1
			ORDER BY id`,
			"%"+search+"%",
		)
	} else {
		rows, err = db.DB.Query("SELECT tracking_id, customer, source, destination, status FROM shipments ORDER BY id")
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var data ShipmentsPageData
	data.Query = search

	for rows.Next() {
		var s Shipment
		if err := rows.Scan(&s.TrackingID, &s.Customer, &s.Source, &s.Destination, &s.Status); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data.Shipments = append(data.Shipments, s)
	}

	t := template.Must(template.ParseFiles("templates/shipments.html"))
	t.Execute(w, data)
}

func UpdateShipmentStatus(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/shipments", http.StatusSeeOther)
		return
	}

	trackingID := r.FormValue("tracking_id")
	status := r.FormValue("status")

	_, err := db.DB.Exec("UPDATE shipments SET status=$1 WHERE tracking_id=$2", status, trackingID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/shipments", http.StatusSeeOther)
}

func DeleteShipment(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/shipments", http.StatusSeeOther)
		return
	}

	trackingID := r.FormValue("tracking_id")

	_, err := db.DB.Exec("DELETE FROM shipments WHERE tracking_id=$1", trackingID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/shipments", http.StatusSeeOther)
}

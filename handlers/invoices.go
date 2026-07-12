package handlers

import (
	"crm/db"
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
)

type Invoice struct {
	ID         int
	TrackingID string
	Customer   string
	Amount     float64
	DueDate    string
	Paid       bool
}

type InvoicesPageData struct {
	Invoices            []Invoice
	UninvoicedShipments []Shipment
	Query               string
}

func InvoicesPage(w http.ResponseWriter, r *http.Request) {

	search := r.URL.Query().Get("q")

	var rows *sql.Rows
	var err error

	if search != "" {
		rows, err = db.DB.Query(`
			SELECT id, tracking_id, customer, amount, COALESCE(due_date::text, ''), paid
			FROM invoices
			WHERE tracking_id ILIKE $1 OR customer ILIKE $1
			ORDER BY id DESC`,
			"%"+search+"%",
		)
	} else {
		rows, err = db.DB.Query("SELECT id, tracking_id, customer, amount, COALESCE(due_date::text, ''), paid FROM invoices ORDER BY id DESC")
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var data InvoicesPageData
	data.Query = search

	for rows.Next() {
		var inv Invoice
		if err := rows.Scan(&inv.ID, &inv.TrackingID, &inv.Customer, &inv.Amount, &inv.DueDate, &inv.Paid); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data.Invoices = append(data.Invoices, inv)
	}

	// Shipments that don't have an invoice yet, for the "create invoice" dropdown.
	shipRows, err := db.DB.Query(`
		SELECT s.tracking_id, s.customer, s.source, s.destination, s.status
		FROM shipments s
		WHERE NOT EXISTS (
			SELECT 1 FROM invoices i WHERE i.tracking_id = s.tracking_id
		)
		ORDER BY s.id
	`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer shipRows.Close()

	for shipRows.Next() {
		var s Shipment
		if err := shipRows.Scan(&s.TrackingID, &s.Customer, &s.Source, &s.Destination, &s.Status); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data.UninvoicedShipments = append(data.UninvoicedShipments, s)
	}

	t := template.Must(template.ParseFiles("templates/invoices.html"))
	t.Execute(w, data)
}

func AddInvoice(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}

	trackingID := r.FormValue("tracking_id")
	amount, _ := strconv.ParseFloat(r.FormValue("amount"), 64)
	dueDate := r.FormValue("due_date")

	var customer string
	err := db.DB.QueryRow("SELECT customer FROM shipments WHERE tracking_id=$1", trackingID).Scan(&customer)
	if err != nil {
		http.Error(w, "That shipment doesn't exist", 400)
		return
	}

	var dueDateArg interface{}
	if dueDate == "" {
		dueDateArg = nil
	} else {
		dueDateArg = dueDate
	}

	_, err = db.DB.Exec(
		"INSERT INTO invoices(tracking_id, customer, amount, due_date, paid) VALUES($1,$2,$3,$4,false)",
		trackingID, customer, amount, dueDateArg,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}

func TogglePaid(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))

	_, err := db.DB.Exec("UPDATE invoices SET paid = NOT paid WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}

func DeleteInvoice(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/invoices", http.StatusSeeOther)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))

	_, err := db.DB.Exec("DELETE FROM invoices WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/invoices", http.StatusSeeOther)
}

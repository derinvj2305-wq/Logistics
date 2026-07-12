package handlers

import (
	"crm/db"
	"database/sql"
	"html/template"
	"net/http"
)

type CustomerSummary struct {
	Name      string
	Total     int
	Delivered int
	InTransit int
	Pending   int
}

type CustomersPageData struct {
	Customers []CustomerSummary
	Query     string
}

func CustomersPage(w http.ResponseWriter, r *http.Request) {

	search := r.URL.Query().Get("q")

	var rows *sql.Rows
	var err error

	baseQuery := `
		SELECT
			customer,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'Delivered') AS delivered,
			COUNT(*) FILTER (WHERE status = 'In Transit') AS in_transit,
			COUNT(*) FILTER (WHERE status = 'Pending') AS pending
		FROM shipments
	`

	if search != "" {
		rows, err = db.DB.Query(baseQuery+`
			WHERE customer ILIKE $1
			GROUP BY customer
			ORDER BY total DESC`,
			"%"+search+"%",
		)
	} else {
		rows, err = db.DB.Query(baseQuery + `
			GROUP BY customer
			ORDER BY total DESC`)
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var data CustomersPageData
	data.Query = search

	for rows.Next() {
		var c CustomerSummary
		if err := rows.Scan(&c.Name, &c.Total, &c.Delivered, &c.InTransit, &c.Pending); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		data.Customers = append(data.Customers, c)
	}

	t := template.Must(template.ParseFiles("templates/customers.html"))
	t.Execute(w, data)
}

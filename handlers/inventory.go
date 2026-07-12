package handlers

import (
	"crm/db"
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
)

type InventoryItem struct {
	ID        int
	ItemName  string
	SKU       string
	Quantity  int
	UnitPrice float64
	Location  string
	Status    string
}

type InventoryPageData struct {
	Items []InventoryItem
	Query string
}

func inventoryStatus(qty int) string {
	switch {
	case qty <= 0:
		return "Out of Stock"
	case qty < 10:
		return "Low Stock"
	default:
		return "In Stock"
	}
}

func InventoryPage(w http.ResponseWriter, r *http.Request) {

	search := r.URL.Query().Get("q")

	var rows *sql.Rows
	var err error

	if search != "" {
		rows, err = db.DB.Query(`
			SELECT id, item_name, sku, quantity, unit_price, warehouse_location
			FROM inventory
			WHERE item_name ILIKE $1 OR sku ILIKE $1 OR warehouse_location ILIKE $1
			ORDER BY id`,
			"%"+search+"%",
		)
	} else {
		rows, err = db.DB.Query("SELECT id, item_name, sku, quantity, unit_price, warehouse_location FROM inventory ORDER BY id")
	}

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var data InventoryPageData
	data.Query = search

	for rows.Next() {
		var it InventoryItem
		var location sql.NullString
		if err := rows.Scan(&it.ID, &it.ItemName, &it.SKU, &it.Quantity, &it.UnitPrice, &location); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		it.Location = location.String
		it.Status = inventoryStatus(it.Quantity)
		data.Items = append(data.Items, it)
	}

	t := template.Must(template.ParseFiles("templates/inventory.html"))
	t.Execute(w, data)
}

func AddInventoryItem(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}

	itemName := r.FormValue("item_name")
	sku := r.FormValue("sku")
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))
	unitPrice, _ := strconv.ParseFloat(r.FormValue("unit_price"), 64)
	location := r.FormValue("warehouse_location")

	_, err := db.DB.Exec(
		"INSERT INTO inventory(item_name, sku, quantity, unit_price, warehouse_location) VALUES($1,$2,$3,$4,$5)",
		itemName, sku, quantity, unitPrice, location,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

func UpdateInventoryQuantity(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))
	quantity, _ := strconv.Atoi(r.FormValue("quantity"))

	_, err := db.DB.Exec("UPDATE inventory SET quantity=$1 WHERE id=$2", quantity, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

func DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/inventory", http.StatusSeeOther)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("id"))

	_, err := db.DB.Exec("DELETE FROM inventory WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/inventory", http.StatusSeeOther)
}

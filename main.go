package main

import (
	"crm/db"
	"crm/handlers"
	"log"
	"net/http"
)

func main() {

	db.ConnectDB()

	http.Handle("/static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", handlers.LoginPage)

	http.HandleFunc("/signup", handlers.SignupPage)

	http.HandleFunc("/register", handlers.Register)

	http.HandleFunc("/login", handlers.Login)

	http.HandleFunc("/logout", handlers.Logout)

	http.HandleFunc("/home", handlers.RequireLogin(handlers.Home))

	http.HandleFunc("/track", handlers.RequireLogin(handlers.AddShipmentPage))

	http.HandleFunc("/shipments", handlers.RequireLogin(handlers.ShipmentsPage))

	http.HandleFunc("/shipments/update", handlers.RequireLogin(handlers.UpdateShipmentStatus))

	http.HandleFunc("/shipments/delete", handlers.RequireLogin(handlers.DeleteShipment))

	http.HandleFunc("/customers", handlers.RequireLogin(handlers.CustomersPage))

	http.HandleFunc("/inventory", handlers.RequireLogin(handlers.InventoryPage))

	http.HandleFunc("/inventory/add", handlers.RequireLogin(handlers.AddInventoryItem))

	http.HandleFunc("/inventory/update", handlers.RequireLogin(handlers.UpdateInventoryQuantity))

	http.HandleFunc("/inventory/delete", handlers.RequireLogin(handlers.DeleteInventoryItem))

	http.HandleFunc("/invoices", handlers.RequireLogin(handlers.InvoicesPage))

	http.HandleFunc("/invoices/add", handlers.RequireLogin(handlers.AddInvoice))

	http.HandleFunc("/invoices/toggle", handlers.RequireLogin(handlers.TogglePaid))

	http.HandleFunc("/invoices/delete", handlers.RequireLogin(handlers.DeleteInvoice))

	http.HandleFunc("/settings", handlers.RequireLogin(handlers.SettingsPage))

	http.HandleFunc("/settings/update-profile", handlers.RequireLogin(handlers.UpdateProfile))

	http.HandleFunc("/settings/change-password", handlers.RequireLogin(handlers.ChangePassword))

	log.Println("Server Running :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))

}

package handlers

import (
	"crm/db"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func LoginPage(w http.ResponseWriter, r *http.Request) {

	t := template.Must(template.ParseFiles("templates/login.html"))
	t.Execute(w, nil)
}

func SignupPage(w http.ResponseWriter, r *http.Request) {

	t := template.Must(template.ParseFiles("templates/signup.html"))
	t.Execute(w, nil)
}

func Register(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/signup", http.StatusSeeOther)
		return
	}

	name := r.FormValue("fullname")
	email := r.FormValue("email")
	password := r.FormValue("password")

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Could not process password", 500)
		return
	}

	_, err = db.DB.Exec("INSERT INTO users(fullname,email,password) VALUES($1,$2,$3)", name, email, string(hashed))

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Login(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	var id int
	var hashedPassword string

	err := db.DB.QueryRow("SELECT id, password FROM users WHERE email=$1", email).Scan(&id, &hashedPassword)

	if err != nil {
		http.Error(w, "Invalid Login", 401)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
		http.Error(w, "Invalid Login", 401)
		return
	}

	createSession(w, r, id)

	http.Redirect(w, r, "/home", http.StatusSeeOther)

}

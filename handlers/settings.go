package handlers

import (
	"crm/db"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type SettingsPageData struct {
	FullName string
	Email    string
	Message  string
	IsError  bool
}

func SettingsPage(w http.ResponseWriter, r *http.Request) {

	userID, ok := getUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	var data SettingsPageData

	err := db.DB.QueryRow("SELECT fullname, email FROM users WHERE id=$1", userID).Scan(&data.FullName, &data.Email)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	q := r.URL.Query()
	data.Message = q.Get("msg")
	data.IsError = q.Get("err") == "1"

	t := template.Must(template.ParseFiles("templates/settings.html"))
	t.Execute(w, data)
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}

	userID, ok := getUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	fullName := r.FormValue("fullname")
	email := r.FormValue("email")

	_, err := db.DB.Exec("UPDATE users SET fullname=$1, email=$2 WHERE id=$3", fullName, email, userID)
	if err != nil {
		http.Redirect(w, r, "/settings?err=1&msg=Could+not+update+profile", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/settings?msg=Profile+updated", http.StatusSeeOther)
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {

	if r.Method != "POST" {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}

	userID, ok := getUserID(r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	currentPassword := r.FormValue("current_password")
	newPassword := r.FormValue("new_password")
	confirmPassword := r.FormValue("confirm_password")

	if newPassword != confirmPassword {
		http.Redirect(w, r, "/settings?err=1&msg=New+passwords+don%27t+match", http.StatusSeeOther)
		return
	}

	var hashedPassword string
	err := db.DB.QueryRow("SELECT password FROM users WHERE id=$1", userID).Scan(&hashedPassword)
	if err != nil {
		http.Redirect(w, r, "/settings?err=1&msg=Something+went+wrong", http.StatusSeeOther)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(currentPassword)); err != nil {
		http.Redirect(w, r, "/settings?err=1&msg=Current+password+is+incorrect", http.StatusSeeOther)
		return
	}

	newHashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		http.Redirect(w, r, "/settings?err=1&msg=Could+not+process+new+password", http.StatusSeeOther)
		return
	}

	_, err = db.DB.Exec("UPDATE users SET password=$1 WHERE id=$2", string(newHashed), userID)
	if err != nil {
		http.Redirect(w, r, "/settings?err=1&msg=Could+not+update+password", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/settings?msg=Password+changed+successfully", http.StatusSeeOther)
}

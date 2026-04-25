package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type PageData struct {
	Title       string
	Heading     string
	CurrentPage string
}

type WebServer struct{}

func renderPage(w http.ResponseWriter, tmplFile string, data PageData) {
	tmpl, err := template.ParseFiles(tmplFile)
	templates := template.Must(tmpl, err)
	templates.ExecuteTemplate(w, filepath.Base(tmplFile), data)
}

func (s WebServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	data := PageData{}

	switch r.URL.Path {
	case "/", "/home":
		data.Title = "Моє місто — Житомир"
		data.Heading = "Ласкаво просимо до Житомира!"
		data.CurrentPage = "home"
		renderPage(w, "home.tpl", data)
	case "/about":
		data.Title = "Про Житомир"
		data.Heading = "Про місто"
		data.CurrentPage = "about"
		renderPage(w, "about.tpl", data)
	case "/attractions":
		data.Title = "Пам'ятки Житомира"
		data.Heading = "Головні пам'ятки"
		data.CurrentPage = "attractions"
		renderPage(w, "attractions.tpl", data)
	case "/gallery":
		data.Title = "Галерея — Житомир"
		data.Heading = "Фотогалерея"
		data.CurrentPage = "gallery"
		renderPage(w, "gallery.tpl", data)
	case "/contacts":
		data.Title = "Контакти"
		data.Heading = "Зв'яжіться з нами"
		data.CurrentPage = "contacts"
		renderPage(w, "contacts.tpl", data)
	default:
		http.NotFound(w, r)
	}
}

func main() {
	server := WebServer{}
	log.Println("Сервер запущено: http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", server))
}

package main

import (
	"html/template"
	"net/http"
	"github.com/gorilla/mux"
)

func readertemplate(w http.ResponseWriter, tmpl string, data interface{}) {t, err := template.ParseFiles("templates/"tmp+ ".html")
if err != nil {
	http.Error(w, err.Error(), http.statusInternalServerError)
	return
}
t.Execute(w, "index", nil)
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]
	renderTemplate(w, "hello", map[string]string{"Name": name})
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler)
	r.HandleFunc("/hello/{name}", helloHandler)

	http.ListenAndServe(":8080", r)
}
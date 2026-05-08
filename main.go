package main

import (
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"time"
)

var urlStore = make(map[string]string)

func urlDomain() string {
	const veriset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const verisize = 6

	rand.Seed(time.Now().UnixNano())

	algoritmaSeti := make([]byte, verisize)
	for i := range algoritmaSeti {
		algoritmaSeti[i] = veriset[rand.Intn(len(veriset))]
	}

	return string(algoritmaSeti)
}

func indexmetre(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Dosya yüklenemedi", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func urlkisaltma(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	realUrl := r.FormValue("url")
	if realUrl == "" {

		fmt.Fprintf(w, "Lütfen geçerli bir değer giriniz")
		return
	}

	kod := urlDomain()
	urlStore[kod] = realUrl

	fmt.Fprintf(w, "Kısaltılmış URL: http://localhost:8080/git/%s", kod)
}

func yonlendir(w http.ResponseWriter, r *http.Request) {
	kod := r.URL.Path[len("/git/"):]
	hedef, varMi := urlStore[kod]

	if !varMi {
		http.Error(w, "Maalesef bu kod sistemde yok.", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, hedef, http.StatusFound)
}

func main() {
	http.HandleFunc("/", indexmetre)
	http.HandleFunc("/kisalt", urlkisaltma)
	http.HandleFunc("/git/", yonlendir)

	fmt.Println("Sunucu 8080 portunda hazır!")
	fmt.Println("Giriş yapın: http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Sunucu başlatılamadı: %v\n", err)
	}
}

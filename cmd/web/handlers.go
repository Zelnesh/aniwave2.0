package main

import (

	"html/template"
	"net/http"
	"encoding/base64"
	"io"
	"strconv"
	"github.com/Zelnesh/aniwave2.0/internals/imgapp"
	"github.com/Zelnesh/aniwave2.0/internals/raitingapp"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles(
		"./ui/templates/base.tmpl",
		"./ui/templates/main.tmpl",
	)
	if err != nil {
		app.logError.Printf("template error: %v", err)
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("render error: %v", err)
		http.Error(w, "Internal Server Error", 500)
		return
	}
}


func (app *application) imgApp(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
		case http.MethodGet:
			app.imgAppGet(w, r)
		case http.MethodPost:
			app.imgAppPost(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}


func (app *application) imgAppGet(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles(
		"./ui/templates/base.tmpl",
		"./ui/templates/img_app.tmpl",
	)

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func (app *application) imgAppPost(w http.ResponseWriter, r *http.Request) {

	body, contentType, err := imgapp.ImgAppGenerator()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer body.Close()

	imgBytes, err := io.ReadAll(body)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	base64Img := base64.StdEncoding.EncodeToString(imgBytes)

	html := `<img src="data:` + contentType + `;base64,` + base64Img + `" class="img-fluid rounded">`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}


func (app *application) onlineRadio(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles(
		"./ui/templates/base.tmpl",
		"./ui/templates/radio.tmpl",
	)

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}


func (app *application) onlineRadioStream(w http.ResponseWriter, r *http.Request) {

	client := &http.Client{}

	resp, err := client.Get("http://pool.anison.fm:9000/AniSonFM(320)")
	if err != nil {
		app.logError.Printf("Radio stream error: %v", err)
		http.Error(w, "Radio unavailable", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "audio/mpeg")
	io.Copy(w, resp.Body)
}

func (app *application) raitingApp (w http.ResponseWriter, r *http.Request) {
	switch r.Method {
		case http.MethodGet:
			app.raitingAppGet(w,r)
		case http.MethodPost:
			app.raitingAppPost(w,r)
		default:
			http.Error(w, "Method Not Allowed...", http.StatusMethodNotAllowed)
	}
}


func (app *application) raitingAppGet(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles(
		"./ui/templates/base.tmpl",
		"./ui/templates/raiting_app.tmpl",
	)
	if err != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
}


func (app *application) raitingAppPost(
	w http.ResponseWriter,
	r *http.Request,
) {

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	genre := r.Form.Get("genre")

	pageStr := r.URL.Query().Get("page")

	if pageStr == "" {
		pageStr = "1"
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		page = 1
	}

	animeList, err := raitingapp.RaitingApp(genre, page)
	if err != nil {

		app.logError.Printf(
			"Failed to fetch anime: %v",
		      err,
		)

		http.Error(
			w,
	     "Failed to fetch anime",
	     http.StatusInternalServerError,
		)

		return
	}

	tmpl, err := template.ParseFiles(
		"./ui/templates/anime_list.tmpl",
	)

	if err != nil {

		app.logError.Printf(
			"Template parse error: %v",
		      err,
		)

		http.Error(
			w,
	     "Template error",
	     http.StatusInternalServerError,
		)

		return
	}

	err = tmpl.ExecuteTemplate(
		w,
		"anime_list",
		animeList,
	)

	if err != nil {

		app.logError.Printf(
			"Template execute error: %v",
		      err,
		)

		http.Error(
			w,
	     "Render error",
	     http.StatusInternalServerError,
		)

		return
	}
}

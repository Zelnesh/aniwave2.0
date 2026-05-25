package main

import (

	"html/template"
	"net/http"
	"encoding/base64"
	"io"
	"github.com/Zelnesh/aniwave2.0/internals/imgapp"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {

		w.WriteHeader(404)
		w.Write([]byte("Web page not found..."))
		return
	}

	tmpl, err := template.ParseFiles("./ui/templates/base.tmpl", "./ui/templates/main.tmpl")
	if err != nil {
		app.logError.Printf("Failed to parse templates: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
	}
}


func (app *application) imgApp (w http.ResponseWriter, r *http.Request) {

	switch r.Method {
		case http.MethodGet:
			app.imgAppGet(w,r)

		case http.MethodPost:
			app.imgAppPost(w,r)

		default:
			http.Error(w, "Method Not Allowed...", http.StatusMethodNotAllowed)
	}

}


func (app *application) imgAppGet (w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("./ui/templates/base.tmpl", "./ui/templates/img_app.tmpl")
	if err != nil {
		app.logError.Printf("Failed to parse template: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
		return
	}
}

func (app *application) imgAppPost(w http.ResponseWriter, r *http.Request) {

	body, contentType, err := imgapp.ImgAppGenerator()
	if err != nil {
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
		return
	}
	defer body.Close()

	imgBytes, err := io.ReadAll(body)
	if err != nil {
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
		return
	}

	base64Img := base64.StdEncoding.EncodeToString(imgBytes)

	html := `<img src="data:` + contentType + `;base64,` + base64Img + `" class="img-fluid rounded">`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}


func (app *application) onlineRadio(w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("./ui/templates/base.tmpl", "./ui/templates/radio.tmpl")
	if err != nil {
		app.logError.Printf("Failed to parse template: %v", err)
		http.Error(w, "internal Server Error...", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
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


func (app *application) raitingAppGet (w http.ResponseWriter, r *http.Request) {

	tmpl, err := template.ParseFiles("./ui/templates/base.tmpl", "./ui/templates/raiting_app.tmpl")
	if err != nil {
		app.logError.Printf("Failed to parse template: %v", err)
		http.Error(w, "Internal Server Error...", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.logError.Printf("Failed to render template: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}


}


func (app *application) raitingAppPost (w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "text/html")

	w.Write([]byte(`
	<h2 style="color: cyan;">
	HTMX is working!
	</h2>
	`))
}

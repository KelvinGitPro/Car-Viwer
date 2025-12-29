package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
)

type Specifications struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type CarModel struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	ManufacturerID int            `json:"manufacturerId"`
	CategoryID     int            `json:"categoryId"`
	Year           int            `json:"year"`
	Specifications Specifications `json:"specifications"`
	Image          string         `json:"image"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type CarView struct {
	CarModel
	ManufacturerName string
}


func fetchManufacturers() (map[int]Manufacturer, error) {
	resp, err := http.Get("http://localhost:3000/api/manufacturers")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var list []Manufacturer
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}

	manufacturers := make(map[int]Manufacturer)
	for _, m := range list {
		manufacturers[m.ID] = m
	}

	return manufacturers, nil
}


func fetchModels() ([]CarModel, error) {
	resp, err := http.Get("http://localhost:3000/api/models")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var models []CarModel
	err = json.NewDecoder(resp.Body).Decode(&models)
	return models, err
}

func main() {
	templates := template.Must(template.ParseFiles(
		"templates/index.html",
		"templates/model.html",
		"templates/compare.html",
	))
http.HandleFunc("/compare", func(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", 400)
		return
	}

	ids := r.Form["ids"]

	models, err := fetchModels()
	if err != nil {
		http.Error(w, "Failed to load models", 500)
		return
	}

	manufacturers, err := fetchManufacturers()
	if err != nil {
		http.Error(w, "Failed to load manufacturers", 500)
		return
	}

	var selected []CarView

	for _, idStr := range ids {
		id, _ := strconv.Atoi(idStr)
		for _, model := range models {
			if model.ID == id {
				selected = append(selected, CarView{
					CarModel:        model,
					ManufacturerName: manufacturers[model.ManufacturerID].Name,
				})
			}
		}
	}

	templates.ExecuteTemplate(w, "compare.html", selected)
})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	models, err := fetchModels()
	if err != nil {
		http.Error(w, "Failed to load models", 500)
		return
	}

	manufacturers, err := fetchManufacturers()
	if err != nil {
		http.Error(w, "Failed to load manufacturers", 500)
		return
	}

	manufacturerFilter := r.URL.Query().Get("manufacturer")
	yearFilter := r.URL.Query().Get("year")

	var views []CarView

	for _, model := range models {
		manName := manufacturers[model.ManufacturerID].Name

		if manufacturerFilter != "" && manufacturerFilter != manName {
			continue
		}

		if yearFilter != "" {
			year, err := strconv.Atoi(yearFilter)
			if err == nil && model.Year != year {
				continue
			}
		}

		views = append(views, CarView{
			CarModel:        model,
			ManufacturerName: manName,
		})
	}

	templates.ExecuteTemplate(w, "index.html", views)
})


	http.HandleFunc("/model", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		models, err := fetchModels()
		if err != nil {
			http.Error(w, "Failed to load model", 500)
			return
		}

		manufacturers, err := fetchManufacturers()
if err != nil {
	http.Error(w, "Failed to load manufacturers", 500)
	return
}

for _, model := range models {
	if model.ID == id {
		view := CarView{
			CarModel:        model,
			ManufacturerName: manufacturers[model.ManufacturerID].Name,
		}
		templates.ExecuteTemplate(w, "model.html", view)
		return
	}
}


		http.NotFound(w, r)
	})

	http.ListenAndServe(":8080", nil)
}

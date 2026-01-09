package main

import (
	"encoding/json"
	"net/http"
)


/* ---------- API helpers ---------- */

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

	m := make(map[int]Manufacturer)
	for _, man := range list {
		m[man.ID] = man
	}
	return m, nil
}

func fetchCategories() (map[int]Category, error) {
	resp, err := http.Get("http://localhost:3000/api/categories")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var list []Category
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}

	c := make(map[int]Category)
	for _, cat := range list {
		c[cat.ID] = cat
	}
	return c, nil
}

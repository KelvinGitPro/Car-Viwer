# Cars Viewer

## Project overview

Cars Viewer is a web application built with **Go** that displays information about car models using an external **Cars API**.  
The application allows users to browse car models, view detailed specifications, filter cars, compare multiple models, and explore cars by category.

The project focuses on:
- Server-side rendering using Go templates
- Client–server communication
- Working with external APIs
- Building a clean and user-friendly interface without JavaScript

---

## Features

- View a list of car models in a responsive grid layout
- View detailed information about a specific car model
- Display manufacturer details (name, country, founding year)
- Filter cars by manufacturer and year
- Compare multiple car models side-by-side
- Browse cars by category
- Image support for car models
- Clean navigation between pages

---

## Technologies used

- **Go** – backend server and application logic
- **HTML / CSS** – user interface and layout
- **Go html/template** – server-side rendering
- **External Cars API (Node.js / Express)** – data source

---


## Setup and installation

1. Run the Cars API

Navigate to the provided API directory and run:

`bash´

cd api

make build

make run


The API will run on:

http://localhost:3000

2. Run the Go server

From the project root:

go run .


The application will be available at:

http://localhost:8080

## Usage guide

Home page (/)
Displays all car models in a grid view.

Car details
Click on a car to view detailed specifications and manufacturer information.

Filtering
Filter cars by manufacturer and/or year using query parameters.

Comparison
Select multiple cars and compare their specifications.

Categories
Browse car models by category.

## Error handling

Invalid routes or IDs return a 404 Not Found

API or server failures return a 500 Internal Server Error with a user-friendly message

The server continues running without crashing when errors occur

## Client–server communication

The Go server fetches data from the external Cars API

Data is processed and passed to HTML templates

User actions (navigation, form submission) trigger server-side requests


## Project structure

```
cars-viewer/
├── main.go
|–– fetchDetails.go
|––– api
├── go.mod
├── templates/
│   ├── index.html
│   ├── model.html
│   ├── compare.html
│   ├── categories.html
│   └── category.html
├── static/
│   └── style.css
└── README.md



## Author

Kelvin and Maxwell
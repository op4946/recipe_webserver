package main

import (
	"database/sql"
	"log"
	"fmt"
	"html/template"
	"net/http"
	"github.com/julienschmidt/httprouter"

	_ "github.com/mattn/go-sqlite3"
)

var sqldb *sql.DB
var templates *template.Template

func main() {
//	Init router module
	router := httprouter.New()

//	Get handle to sqlite database
	var err error
	sqldb, err = sql.Open("sqlite3", "./recipes.db")

	if err != nil {
		fmt.Println("Error initializing sqlite database - ", err)
		return
	}

	templates, err = template.ParseGlob("templates/*")

	if err != nil {
		fmt.Println("Error parsing templates - ", err)
		return
	}

//	Set root page to be handled by the function `GetIndex`
	router.GET("/", GetIndex)

	router.GET("/add_recipe", GetAddRecipe)
	router.POST("/add_recipe", PostAddRecipe)

	router.POST("/edit_recipe", PostEditRecipe)

	router.ServeFiles("/static/*filepath", http.Dir("static/"))

	fmt.Println("Started server on :8080")
//	Start webserver
	log.Fatal(http.ListenAndServe(":8080", router))
}

func GetIndex(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	statement, _ := sqldb.Prepare("SELECT name, ingredients, description FROM recipes ORDER BY id")
	rows, err := statement.Query();

	if err != nil {
		fmt.Println("Error query database for recipes - ", err)
	//	Send error code 500 to user
		w.WriteHeader(500)
		return
	}

//	Initialize anonymous struct to hold recipe information
	var Recipe_Data = struct {
		Name []string
		Ingredients []string
		Description []string
	}{}

	var name string
	var description string
	var ingredients string

	for rows.Next() {
		rows.Scan(&name,  &ingredients, &description)
		Recipe_Data.Name = append(Recipe_Data.Name, name)
		Recipe_Data.Ingredients = append(Recipe_Data.Ingredients, ingredients)
		Recipe_Data.Description = append(Recipe_Data.Description, description)
	}

	err = templates.ExecuteTemplate(w, "home.html", Recipe_Data)

	if err != nil {
		fmt.Println("Err executing templates while serving / - ", err)
		return
	}
}

func GetAddRecipe(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	http.ServeFile(w, r, "static/add_recipe.html")
}

func PostAddRecipe(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	r.ParseForm()

	statement, _ := sqldb.Prepare("INSERT INTO recipes (name, ingredients, description) VALUES(?, ?, ?)")

	_, err := statement.Exec(r.PostForm["name"][0], r.PostForm["ingredients"][0], r.PostForm["description"][0])

	if err != nil {
		fmt.Println("Error adding new recipe to database - ", err)
		fmt.Fprint(w, "Encountered critical error when trying to add recipe")
		w.WriteHeader(500)
		return
	}

	http.Redirect(w, r, "/", 303)
}

func PostEditRecipe(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	r.ParseForm()

	statement, _ := sqldb.Prepare("UPDATE recipes SET name=?, ingredients=?, description=? WHERE id=?")

	_, err := statement.Exec(r.PostForm["name"][0], r.PostForm["ingredients"][0], r.PostForm["description"][0], r.PostForm["id"][0])

	if err != nil {
		fmt.Println("Error updating recipe - ", err)
		fmt.Fprint(w, "Encountered critical error trying to update recipe")
		w.WriteHeader(500)
		return
	}

	http.Redirect(w, r, "/", 303)
}

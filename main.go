package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type movie struct{
	ID string `json:"id"`
	Isbn string `json:"isbn"`
	Title string `json:"title"`
	Director *director `json:"director"`
}

type director struct{
	Firstname string `json:"firstname"`
	Lastname string `json:"lastname"`
}

var movies []movie

func getMovies(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

func createMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-type", "application/json")
	var movie movie
	_ = json.NewDecoder(r.Body).Decode(&movie)
	movie.ID = strconv.Itoa((rand.Intn(100000000)))
	movies = append(movies, movie)
	json.NewEncoder(w).Encode(movie)
	
}

func getMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for _, item := range movies{

		if item.ID == params["id"]{
			err := json.NewEncoder(w).Encode(item)
            if err != nil {
                http.Error(w, "Failed to encode response", http.StatusInternalServerError)
                return
            }
            return
		}
	}
}

func updateMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for index, item := range movies{

		if item.ID == params["id"]{
			movies = append(movies[:index], movies[:index+1]...)
			var movie movie
			_ = json.NewDecoder(r.Body).Decode(&movie)
			movie.ID = params["id"]
			movies = append(movies, movie)
			json.NewEncoder(w).Encode(movie)
			return
		}
	}
}

func deleteMovie(w http.ResponseWriter, r * http.Request){
	w.Header().Set("Content-type", "application/json")
	params := mux.Vars(r)
	for index, item := range movies{

		if item.ID == params["id"]{
			movies = append(movies[:index], movies[:index+1]...)
			break
		}
	}
}

func main(){
	r := mux.NewRouter()

	movies = append(movies, movie{ID :"1", Isbn: "48", Title: "avengers", Director: &director{Firstname: "alex", Lastname: "ojeniweh"}})
	movies = append(movies, movie{ID :"2", Isbn: "49", Title: "F1", Director: &director{Firstname: "john", Lastname: "doe"}})
	movies = append(movies, movie{ID :"3", Isbn: "50", Title: "avatar", Director: &director{Firstname: "lex", Lastname: "jenni"}})
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Println("starting server at port 8000")
	log.Fatal(http.ListenAndServe(":8000", r))

}
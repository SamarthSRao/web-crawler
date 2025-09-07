package main

import (
	"fmt"
	"my-go-app/crawler"
	"net/http"

	"github.com/gorilla/mux"
)

//func crawlForEngines(w http.ResponseWriter, r *http.Request) {
//vars := mux.Vars(r)
//vin := vars["vin"]

// fmt.Fprintf(w, "You used this vin:  %s", vin)
// }
func main() {
	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/{vin}", crawler.CrawlForEngines)

	fmt.Println("We are ruinning on localhost:8000/{vin}")

	http.ListenAndServe(":8000", router)
}

package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		log.Println("hello")
		d, _ := ioutil.ReadAll(r.Body)
		fmt.Fprintf(rw, "Hello, %s", d)
	})

	http.HandleFunc("/goodbye", func(http.ResponseWriter, *http.Request) {
		log.Println("goodbye")
	})
	http.ListenAndServe(":9090", nil)
}

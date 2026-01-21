package main

import (
	"log"
	"net/http"
	"test_trademark_holder/handler"
)

func main() {
	handler := handler.NewHandler()
	http.HandleFunc("/getReportChat", handler.GetReportChat)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}

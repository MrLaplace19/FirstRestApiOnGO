package main

import (
	"fmt"
	"log"
	"net/http"
	"companyminers/https"
)

func main() {
	s := https.NewServer()
	go s.Enterpice.RunPassiveEnterprice()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /balance", s.StatusHandler)
	mux.HandleFunc("GET /miners/info", s.InfoAboutMinersHandler)
	mux.HandleFunc("POST /miners", s.BuyMinerHandler)
	mux.HandleFunc("GET /miners", s.LookMinersHandler)

	mux.HandleFunc("GET /equipments/info", s.InfoAboutEquipmentsHandler)
	mux.HandleFunc("POST /equipments",s.BuyEquimentHandler)

	mux.HandleFunc("POST /END", s.FinishHandler)
	fmt.Println("Сервер запущен на порту 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("СЕрвер не запускается ", err)
	}
}

package https

import (
	"companyminers/models/enterpise"
	models "companyminers/models/miners" 
	"encoding/json"
	"net/http"
)

type Server struct {
	Enterpice enterpice.Enterprice
}

func NewServer() *Server {
	return &Server{
		Enterpice: *enterpice.NewEnterprice(),
	}
}

func responseWithError(w http.ResponseWriter, statusCode int, message interface{}){
	response, err := json.Marshal(message)
	if err != nil {
		http.Error(w, "Failed to encode error message", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(response)
}


func (s *Server) StatusHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}


	balance := s.Enterpice.Balance.Load()
	res := BalanceInfo{
		Balance: balance,
	}
	
	responseWithError(w, http.StatusOK, res)
}

func (s *Server) InfoAboutMinersHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	res := InfoAboutMinersResponse{
		Little:  enterpice.Miners_sell[models.MinerTypeLittle],
		Default: enterpice.Miners_sell[models.MinerTypeDefault],
		Super:   enterpice.Miners_sell[models.MinerTypeSuper],
	}
	responseWithError(w, http.StatusOK, res)
}

func (s *Server) BuyMinerHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req := BuyMinerRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Failed to encode error message", http.StatusInternalServerError)
	}

	_, ok :=enterpice.Miners_sell[req.Type]
	if !ok {
		http.Error(w, "Miner type not found", http.StatusNotFound)
		return
	}

	info, err := s.Enterpice.BuyMiner(req.Type)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	responseWithError(w, http.StatusOK, info)
}

func (s *Server) LookMinersHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	class := r.URL.Query().Get("class")

	if class != "" {
		for _, v := range s.Enterpice.ListWorker {
			if string(v.Info().Class) == class {
				responseWithError(w, http.StatusOK, v.Info())
			}
		}
		return
	}

	ls := s.Enterpice.ListWorker
	for _, v := range ls{
		responseWithError(w, http.StatusOK, v.Info())
	}
}




func (s *Server) InfoAboutEquipmentsHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet{
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	info := s.Enterpice.Equipments
	responseWithError(w, http.StatusOK, info)
}

func (s *Server) BuyEquimentHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	req := BuyEquipmentRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Failed to encode error message", http.StatusInternalServerError)
	}

	err := s.Enterpice.BuyEquiment(req.Type)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	responseWithError(w, http.StatusOK, "Успешно куплено")
}

func (s *Server) FinishHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.Enterpice.GameFinish() {
		s.Enterpice.StopEnterprice()
		responseWithError(w, http.StatusOK, "Поздравляем! Вы выиграли!")
	} else {
		responseWithError(w, http.StatusOK, "Игра продолжается. У вас еще есть шанс!")
	}
}

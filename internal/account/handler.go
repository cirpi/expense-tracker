package account

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type handler struct {
	service
}

func NewHandler(svc service) handler {
	return handler{svc}
}

func (h handler) GetAccountsHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("userId")
	res, er := h.service.GetAccounts(userId)
	if er != nil {
		http.Error(w, "invalid user id", 400)
		return
	}
	bys, er := json.Marshal(res)
	if er != nil {
		http.Error(w, "something went wrong", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, string(bys))
}

func (h handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /accounts", h.GetAccountsHandler)
}

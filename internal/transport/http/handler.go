package transporthttp

import (
	"encoding/json"
	"net/http"
	"status-service/internal/usecases"
)

type LinkHandler struct {
	createService *usecases.CreateService
	getService    *usecases.GetService
}

func NewLinkHandler(createService *usecases.CreateService, getService *usecases.GetService) *LinkHandler {
	return &LinkHandler{
		createService: createService,
		getService:    getService,
	}
}

func WriteJSON(w http.ResponseWriter, status int, payload any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(payload)
}

func WritePDF(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="report.pdf"`)
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req CreateRequest
	err := dec.Decode(&req)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	serviceResp, err := h.createService.Create(ctx, usecases.CreateRequest{AddressList: req.AddressList})
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	resp := CreateResponse{
		LinkList:    serviceResp.LinkList,
		EntryNumber: serviceResp.EntryNumber,
	}

	WriteJSON(w, http.StatusCreated, resp)
}

func (h *LinkHandler) Get(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req GetRequest
	err := dec.Decode(&req)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	serviceResp, err := h.getService.Get(ctx, usecases.GetRequest{EntryNumbers: req.EntryNumberList})
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	resp, err := RenderPDF(serviceResp.LinkList)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	WritePDF(w, resp)
}

package api

import (
	"encoding/json"
	"net/http"

	"github.com/andremedeiros/inferno/internal/service"
)

type API struct {
	aggregatorSvc *service.Aggregator
}

func NewAPI(aggregatorSvc *service.Aggregator) *API {
	return &API{aggregatorSvc: aggregatorSvc}
}

func (api *API) GetLocations(w http.ResponseWriter, r *http.Request) {
	nodes, err := api.aggregatorSvc.Aggregate(r.Context(), nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

		return
	}

	locations := make([]*service.LocationNode, 0, len(nodes))
	for _, node := range nodes {
		locations = append(locations, node)
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(locations)
}

package ctl

import (
	"ekhoes-server/auth"
	"ekhoes-server/cache"
	"ekhoes-server/internal/queue"
	"encoding/json"
	"log"
	"net/http"
)

func GetJobsHdl(w http.ResponseWriter, r *http.Request) {
	_, err := auth.CheckAuthorization(r)

	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	producer := queue.NewProducer(cache.RedisGetConnection())

	jobs, err := producer.GetJobs(r.Context(), "emails")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(jobs); err != nil {
		log.Println(err)
	}
}

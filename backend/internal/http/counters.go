package http

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	db "github.com/larsa/pwa-counter/backend/internal/db"
	"github.com/larsa/pwa-counter/backend/internal/logging"
)

// CreateCounter handles POST /api/counters
func CreateCounter(w http.ResponseWriter, r *http.Request, userID int) {
	var req CreateCounterRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.Type == "" {
		req.Type = "standard"
	}
	counter, err := db.InsertCounter(userID, req.Name, req.Step, req.Initial, req.Type, req.Frequency, req.AlertWindow)
	if err != nil {
		log.Printf("Insert counter failed: %v", err)
		logging.Global.LogError("CreateCounter", "Insert counter failed", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	CountersTotal.Inc()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(counter); err != nil {
		log.Printf("JSON encode failed: %v", err)
		logging.Global.LogError("CreateCounter", "JSON encode failed", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

// ListCounters handles GET /api/counters
func ListCounters(w http.ResponseWriter, r *http.Request, userID int) {
	tagIDStr := r.URL.Query().Get("tag_id")
	var counters []*db.Counter
	var err error
	if tagIDStr != "" {
		tagID, err := strconv.Atoi(tagIDStr)
		if err != nil {
			http.Error(w, "invalid tag_id", http.StatusBadRequest)
			return
		}
		counters, err = db.GetCountersByTag(userID, tagID)
	} else {
		counters, err = db.GetCountersForUser(userID)
	}
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := make([]counterResponse, 0, len(counters))
	for _, c := range counters {
		user, err := db.GetUserByID(c.UserID)
		email := "unknown"
		if err == nil {
			email = user.Email
		}
		resp = append(resp, counterResponse{
			ID:              c.ID,
			UserEmail:       email,
			Name:            c.Name,
			CreateTime:      c.CreateTime,
			ArchiveTime:     c.ArchiveTime,
			DeleteTime:      c.DeleteTime,
			Step:            c.Step,
			InitialValue:    c.InitialValue,
			Type:            c.Type,
			Frequency:       c.Frequency,
			AlertWindow:     c.AlertWindow,
			Overdue:         c.Overdue,
			LastPerformedAt: c.LastPerformedAt,
			PriorityScore:   c.PriorityScore,
			RepeatStatus:    c.RepeatStatus,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("JSON encode failed: %v", err)
		logging.Global.LogError("ListCounters", "JSON encode failed", err)
	}
}

// UpdateCounter handles PUT/PATCH /api/counters
func UpdateCounter(w http.ResponseWriter, r *http.Request, userID int) {
	var req UpdateCounterRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.Type == "" {
		req.Type = "standard"
	}

	// Validate edit permission (owner or shared via tag).
	canEdit, err := db.CanUserEditCounter(userID, req.ID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if !canEdit {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	updated, err := db.UpdateCounter(req.ID, req.Name, req.Step, req.InitialValue, req.Type, req.Frequency, req.AlertWindow, req.Overdue)
	if err != nil {
		log.Printf("Update counter failed: %v", err)
		logging.Global.LogError("UpdateCounter", "Update counter failed", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if updated {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// ArchiveCounter handles PUT/PATCH /api/counters/{id}
func ArchiveCounter(w http.ResponseWriter, r *http.Request, userID int) {
	counterIDStr := r.PathValue("id")
	counterID, err := strconv.Atoi(counterIDStr)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var req ArchiveCounterRequest
	if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var t *time.Time
	if req.ArchiveTime != nil && *req.ArchiveTime != "" {
		parsed, err := time.Parse(time.RFC3339, *req.ArchiveTime)
		if err != nil {
			http.Error(w, "invalid date format", http.StatusBadRequest)
			return
		}
		t = &parsed
	}

	updated, err := db.SetCounterArchiveTime(userID, counterID, t)
	if err != nil {
		log.Printf("Set archive time failed: %v", err)
		logging.Global.LogError("ArchiveCounter", "Set archive time failed", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if updated {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "not found", http.StatusNotFound)
	}
}

// DeleteCounter handles DELETE /api/counters/{id}
func DeleteCounter(w http.ResponseWriter, r *http.Request, userID int) {
	counterIDStr := r.PathValue("id")
	counterID, err := strconv.Atoi(counterIDStr)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	updated, err := db.SoftDeleteCounter(userID, counterID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if updated {
		CountersDeletedTotal.Inc()
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "not found", http.StatusNotFound)
	}
}

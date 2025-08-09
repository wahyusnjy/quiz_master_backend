package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"quiz-master/backend/models"
)

// SubmitResult creates a new quiz result
func SubmitResult(w http.ResponseWriter, r *http.Request) {
	var result models.Result
	if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	res, err := DB.Exec("INSERT INTO results (participant_id, score) VALUES (?, ?)", result.ParticipantID, result.Score)
	if err != nil {
		http.Error(w, "Failed to submit result", http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()
	result.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
}

// GetResultsByParticipantID fetches all results for a given participant
func GetResultsByParticipantID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	participantID, err := strconv.Atoi(vars["participantId"])
	if err != nil {
		http.Error(w, "Invalid participant ID", http.StatusBadRequest)
		return
	}

	rows, err := DB.Query("SELECT id, participant_id, score, created_at FROM results WHERE participant_id = ?", participantID)
	if err != nil {
		http.Error(w, "Failed to fetch results", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []models.Result
	for rows.Next() {
		var res models.Result
		if err := rows.Scan(&res.ID, &res.ParticipantID, &res.Score, &res.CreatedAt); err != nil {
			http.Error(w, "Failed to scan result", http.StatusInternalServerError)
			return
		}
		results = append(results, res)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// GetResultsByQuizID fetches all results for a given quiz
func GetResultsByQuizID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	quizID, err := strconv.Atoi(vars["quizId"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	rows, err := DB.Query(`
		SELECT r.id, r.participant_id, r.score, r.created_at
		FROM results r
		JOIN participants p ON r.participant_id = p.id
		WHERE p.quiz_id = ?
	`, quizID)
	if err != nil {
		http.Error(w, "Failed to fetch results", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []models.Result
	for rows.Next() {
		var res models.Result
		if err := rows.Scan(&res.ID, &res.ParticipantID, &res.Score, &res.CreatedAt); err != nil {
			http.Error(w, "Failed to scan result", http.StatusInternalServerError)
			return
		}
		results = append(results, res)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
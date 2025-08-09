package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-master/backend/models"
	"strconv"

	"github.com/gorilla/mux"
)

func JoinQuiz(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	quizID, err := strconv.Atoi(vars["quizId"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	var participant models.Participant
	if err := json.NewDecoder(r.Body).Decode(&participant); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	participant.QuizID = quizID


	var quizExists bool 
	err = DB.QueryRow("SELECT EXIST (SELECT 1 FROM quizzes WHERE id = ?)", quizID).Scan(&quizExists)
	if err != nil || !quizExists {
		http.Error(w, "Quiz not found", http.StatusNotFound)
		return
	}

	res, err := DB.Exec("INSERT INTO participants (name, quiz_id) VALUES (?, ?)", participant.Name, participant.QuizID)
	if err != nil {		http.Error(w, "Error joining quiz", http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()
	participant.ID = int(id)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(participant)	
}

// GetParticipantsByQuizID fetches all participants for a given quiz
func GetParticipantsByQuizID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	quizID, err := strconv.Atoi(vars["quizId"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	rows, err := DB.Query("SELECT id, name, quiz_id, user_id, joined_at FROM participants WHERE quiz_id = ?", quizID)
	if err != nil {
		http.Error(w, "Failed to fetch participants", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var participants []models.Participant
	for rows.Next() {
		var p models.Participant
		if err := rows.Scan(&p.ID, &p.Name, &p.QuizID, &p.UserID, &p.JoinedAt); err != nil {
			http.Error(w, "Failed to scan participant", http.StatusInternalServerError)
			return
		}
		participants = append(participants, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(participants)
}

func GetResultByParticipantID (w http.ResponseWriter, r *http.Request){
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


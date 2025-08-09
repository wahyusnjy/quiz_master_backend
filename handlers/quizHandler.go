package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"quiz-master/backend/models"

	"github.com/gorilla/mux"
)

// CreateQuiz creates a new quiz
func CreateQuiz(w http.ResponseWriter, r *http.Request) {
	var quiz models.Quiz
	if err := json.NewDecoder(r.Body).Decode(&quiz); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Generate a unique 6-character alphanumeric code for the quiz
	quiz.Code = generateUniqueCode()

	res, err := DB.Exec("INSERT INTO quizzes (title, code) VALUES (?, ?)", quiz.Title, quiz.Code)
	if err != nil {
		log.Printf("Failed to create quiz: %v", err)
		http.Error(w, "Failed to create quiz", http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()
	quiz.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(quiz)
}

// GetQuizByID fetches a quiz by its ID
func GetQuizByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	var quiz models.Quiz
	err = DB.QueryRow("SELECT id, title, code FROM quizzes WHERE id = ?", id).Scan(&quiz.ID, &quiz.Title, &quiz.Code)
	if err != nil {
		http.Error(w, "Quiz not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quiz)
}

// GetQuizByCode fetches a quiz by its unique code
func GetQuizByCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	code := vars["code"]

	var quiz models.Quiz
	err := DB.QueryRow("SELECT id, title, code FROM quizzes WHERE code = ?", code).Scan(&quiz.ID, &quiz.Title, &quiz.Code)
	if err != nil {
		http.Error(w, "Quiz not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quiz)
}

// AddQuestionToQuiz handles adding a question with its answers to a specific quiz
func AddQuestionToQuiz(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	quizID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	var question models.Question
	if err := json.NewDecoder(r.Body).Decode(&question); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Insert question
	res, err := DB.Exec("INSERT INTO questions (quiz_id, question) VALUES (?, ?)", quizID, question.Question)
	if err != nil {
		log.Printf("Failed to insert question: %v", err)
		http.Error(w, "Failed to add question", http.StatusInternalServerError)
		return
	}
	questionID, _ := res.LastInsertId()
	question.ID = int(questionID)

	// Insert answers for the question
	for _, answer := range question.Answers {
		_, err := DB.Exec("INSERT INTO answers (question_id, answer, is_correct, explanation) VALUES (?, ?, ?, ?)",
			questionID, answer.Answer, answer.IsCorrect, answer.Explanation)
		if err != nil {
			log.Printf("Failed to insert answer: %v", err)
			http.Error(w, "Failed to add answers", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(question)
}

// GetQuestionsByQuizID fetches all questions for a given quiz ID, including their answers
func GetQuestionsByQuizID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	quizID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid quiz ID", http.StatusBadRequest)
		return
	}

	rows, err := DB.Query("SELECT id, question FROM questions WHERE quiz_id = ?", quizID)
	if err != nil {
		http.Error(w, "Failed to fetch questions", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		if err := rows.Scan(&q.ID, &q.Question); err != nil {
			log.Printf("Failed to scan question: %v", err)
			continue
		}

		// Fetch answers for the current question
		answerRows, err := DB.Query("SELECT id, answer, is_correct, explanation FROM answers WHERE question_id = ?", q.ID)
		if err != nil {
			log.Printf("Failed to fetch answers for question %d: %v", q.ID, err)
			continue
		}
		defer answerRows.Close()

		var answers []models.Answer
		for answerRows.Next() {
			var a models.Answer
			if err := answerRows.Scan(&a.ID, &a.Answer, &a.IsCorrect, &a.Explanation); err != nil {
				log.Printf("Failed to scan answer: %v", err)
				continue
			}
			answers = append(answers, a)
		}
		q.Answers = answers
		questions = append(questions, q)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(questions)
}

// Utility function to generate a simple unique code (for demonstration)
func generateUniqueCode() string {
	// A real implementation would check for uniqueness in the database
	// This is a simple placeholder.
	return strings.ToUpper(strconv.FormatInt(time.Now().UnixNano(), 36))[:6]
}
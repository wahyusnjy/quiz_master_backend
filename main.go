package main

import (
	"log"
	"net/http"
	"quiz-master/backend/database"
	"quiz-master/backend/handlers"
	"quiz-master/backend/models"

	"github.com/gorilla/mux"
)

func main() {
	db := database.InitDB()
	defer db.Close()

	models.DB = db
	handlers.DB = db

	router := mux.NewRouter()

	// API Routes for users
	router.HandleFunc("/users", handlers.GetUsers).Methods("POST")
	router.HandleFunc("/users/{id}", handlers.GetUsersByID).Methods("GET")
	router.HandleFunc("/users/login", handlers.Login).Methods("POST")
	router.HandleFunc("/users/create", handlers.CreateUser).Methods("POST")
	
	// API Routes for quizzes
	router.HandleFunc("/quizzes", handlers.CreateQuiz).Methods("POST")
	router.HandleFunc("/quizzes/{id}", handlers.GetQuizByID).Methods("GET")
	router.HandleFunc("/quizzes/code/{code}", handlers.GetQuizByCode).Methods("GET")
	router.HandleFunc("/quizzes/{id}/questions", handlers.AddQuestionToQuiz).Methods("POST")
	router.HandleFunc("/quizzes/{id}/questions", handlers.GetQuestionsByQuizID).Methods("GET")

	// API Routes for participants
	router.HandleFunc("quizzes/{quizId}/join", handlers.JoinQuiz).Methods("POST")
	router.HandleFunc("quizzes/{quizId}/participants", handlers.GetParticipantsByQuizID).Methods("GET")

	// API Routes for results
	router.HandleFunc("/results", handlers.SubmitResult).Methods("GET")
	router.HandleFunc("/participants/{participantId}/results", handlers.GetResultByParticipantID).Methods("GET")
	router.HandleFunc("/quizzes/{quizId}/results", handlers.GetResultsByQuizID).Methods("GET")

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}
}	
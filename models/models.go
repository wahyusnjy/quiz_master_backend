package models

import (
	"time"

	"database/sql"
)


var DB *sql.DB

type User struct {
	ID	   int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Quiz struct {
	ID		  int    `json:"id"`
	Title	  string `json:"title"`
	Code	  string `json:"code"`
}

type Participant struct {
	ID		 	int    		`json:"id"`	
	Name 	 	string 		`json:"name"`
	QuizID	 	int    		`json:"quiz_id"`
	UserID   	*int   		`json:"user_id"`
	JoinedAt 	time.Time	`json:"joined_at"`
}

type Question struct {
	ID        		int    		`json:"id"`
	QuizID    		int    		`json:"quiz_id"`
	Question      	string 		`json:"question"`
	Answers   		[]Answer	`json:"answers"`
}

type Answer struct {
	ID				int    `json:"id"`
	QuestionID 		int    `json:"question_id"`
	Answer			string `json:"answer"`
	IsCorrect		bool   `json:"is_correct"`
	Explanation		string `json:"explanation"`
}

type Result struct {
	ID 		  		int       `json:"id"`
	ParticipantID 	int       `json:"participant_id"`
	Score 			int       `json:"score"`
	CreatedAt 		time.Time `json:"created_at"`
}


type LoginRequest struct {
	Email   	string `json:"email"`
	Password 	string `json:"password"`
}
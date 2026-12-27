package handler

import (
	"time"

	"github.com/google/uuid"
	domain_word "github.com/shodruzhoshimzoda/vocabulary/internal/domain/word"
)

// WordRequest - word request body
type WordRequest struct {
	EN 		string 		`json:"en"`
	RU 		string 		`json:"ru"`
	Info 	string		`json:"info"`
	Level string 		`json:"level"`
	CollectionID *uuid.UUID `json:"collection_id"`
}

//  WordResponse - word response body
type WordResponse struct {
	ID 			uuid.UUID		`json:"id"`
	Version 	int64 `json:"version"`
	EN 			string 			`json:"en"`
	RU 			string 			`json:"ru"`
	Info 		string			`json:"info"`
	IsFavorite 	bool 			`json:"is_favorite"`
	Level		string 			`json:"level"`
	CollectionID *uuid.UUID `json:"collection_id"`
	CreatedAt 	time.Time		`json:"created_at"`
	UpdatedAt 	time.Time		`json:"updated_at"`

}

func toWordResponse(w domain_word.Word) WordResponse {
	return WordResponse{
		ID: w.ID,
		Version: w.Version,
		EN: w.EN,
		RU: w.RU,
		IsFavorite: w.IsFavorite,
		Info: w.Info,
		Level: string(w.Level),
		CollectionID: w.CollectionID,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}

func toWordResponses(words []domain_word.Word) []WordResponse {
	wordList := make([]WordResponse,0, len(words))

	for _, word := range words {
		wordList = append(wordList, toWordResponse(word))
	}

	return wordList
}

type FavoriteRequest struct {
	IsFavorite *bool `json:"is_favorite"`
}
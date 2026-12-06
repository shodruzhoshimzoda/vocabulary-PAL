package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)




const MaxCollectionNameLen = 100 

var (
	ErrCollectionNotFound = errors.New("collection not found")
	ErrCollectionExists   = errors.New("collection already exists")
)


type CollectionKind string

const (
	KindMovies 		CollectionKind = "movie"
	KindSeries 		CollectionKind = "series"
	KindBooks 		CollectionKind = "book"
	KindGames 		CollectionKind = "game"
	KindOther 		CollectionKind = "other"

)




var CollectionKinds = []CollectionKind{KindBooks, KindMovies, KindSeries, KindGames,KindOther}


func	(k CollectionKind)  Valid()  bool {


	for _, v := range CollectionKinds {
		if v == k {
			return true
			
		}
	}

	return false
}

type Collection struct {
	ID 				uuid.UUID
	Name 			string
	Kind 			CollectionKind
	CreatedAt 		time.Time
	UpdatedAt 		time.Time
}



type CollectionInput struct {
	Name 		string
	Kind 		CollectionKind
}


// NewCollectionInput trims and checks the data. An empty kind means "other".
func NewCollectionInput(name, kind string) (CollectionInput, error) {
	collection := CollectionInput{
		Name: strings.TrimSpace(name),
		Kind: CollectionKind(strings.ToLower(strings.TrimSpace(kind))),
	}
	if collection.Kind == "" {
		collection.Kind = KindOther
	}

	fields := map[string]string{}
	switch {
	case collection.Name == "":
		fields["name"] = "required"
	case utf8.RuneCountInString(collection.Name) > MaxCollectionNameLen:
		fields["name"] = "too long"
	}
	if !collection.Kind.Valid() {
		fields["kind"] = "invalid"
	}

	if len(fields) > 0 {
		return CollectionInput{}, &ValidationError{Fields: fields}
	}
	return collection, nil
}



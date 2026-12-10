package domain

import (
	"errors"
	"strings"
)

// MaxImportWords - how many words one import may contain.
const MaxImportWords = 1000

// RawImportItem - one unchecked entry from an import file.
type RawImportItem struct {
	EN             string
	RU             string
	Info           string
	Level          string
	Collection     string // Collection name if this collectiona is was not exists it will be created
	CollectionKind string // new collection type: movie, series, book, game, other
	IsFavorite     bool
}

// ImportItem - a checked entry that is ready to be saved.
type ImportItem struct {
	Word           WordInput
	IsFavorite     bool
	CollectionName string // emty id word without collection
	CollectionKind CollectionKind
}

// ImportFailure - an entry that was not imported, and why.
type ImportFailure struct {
	Index  int // word number in file
	EN     string
	Fields map[string]string
}

type ImportResult struct {
	Created            int
	Skipped            int // the words were already in vocabulary
	CollectionsCreated int
	Failed             []ImportFailure
}

// NewImportItem checks one entry of the import file with the same rules as the normal forms.
func NewImportItem(raw RawImportItem) (ImportItem, error) {
	fields := map[string]string{}

	word, err := NewWordInput(raw.EN, raw.RU, raw.Info, raw.Level)
	var ve *ValidationError
	if errors.As(err, &ve) {
		for field, reason := range ve.Fields {
			fields[field] = reason
		}
	} else if err != nil {
		return ImportItem{}, err
	}

	item := ImportItem{Word: word, IsFavorite: raw.IsFavorite}

	if name := strings.TrimSpace(raw.Collection); name != "" {
		collection, err := NewCollectionInput(name, raw.CollectionKind)
		if errors.As(err, &ve) {
			if reason, ok := ve.Fields["name"]; ok {
				fields["collection"] = reason
			}
			if reason, ok := ve.Fields["kind"]; ok {
				fields["collection_kind"] = reason
			}
		} else if err != nil {
			return ImportItem{}, err
		} else {
			item.CollectionName = collection.Name
			item.CollectionKind = collection.Kind
		}
	}

	if len(fields) > 0 {
		return ImportItem{}, &ValidationError{Fields: fields}
	}
	return item, nil
}
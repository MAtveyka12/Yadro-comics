package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
)

type WordsService interface {
	NormalizeWords(phrase string) ([]string, error)
	extractWords(text string) []string
	ValidateRequest(phrase string) error
}

type wordsService struct {
	maxMessageSize int
	stopWords      map[string]bool
}

func NewWordsService(maxMessageSize int) WordsService {
	stopWords := map[string]bool{
		"a": true, "an": true, "and": true, "are": true, "as": true, "at": true,
		"be": true, "by": true, "for": true, "from": true, "has": true, "he": true,
		"in": true, "is": true, "it": true, "its": true, "of": true, "on": true,
		"that": true, "the": true, "to": true, "was": true, "will": true, "with": true,
		"i": true, "you": true, "me": true, "him": true, "her": true, "us": true,
		"them": true, "who": true, "what": true, "where": true, "when": true, "why": true,
		"how": true, "or": true, "but": true, "so": true, "if": true, "then": true,
		"this": true, "these": true, "those": true, "my": true, "your": true, "his": true,
		"our": true, "their": true,
	}

	return &wordsService{
		maxMessageSize: maxMessageSize,
		stopWords:      stopWords,
	}
}

func (s *wordsService) NormalizeWords(phrase string) ([]string, error) {
	err := s.ValidateRequest(phrase)
	if err != nil {
		return nil, err
	}

	words := s.extractWords(phrase)
	seen := make(map[string]bool)

	var normalizedWords []string

	for _, word := range words {
		if s.stopWords[strings.ToLower(word)] {
			continue
		}

		stemmed, _ := snowball.Stem(word, "english", true)
		if stemmed != "" && !seen[stemmed] {
			normalizedWords = append(normalizedWords, stemmed)
			seen[stemmed] = true
		}
	}

	return normalizedWords, nil
}

func (s *wordsService) extractWords(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func (s *wordsService) ValidateRequest(phrase string) error {
	if len(phrase) > s.maxMessageSize {
		return fmt.Errorf("message size exceeds limit: %d bytes", s.maxMessageSize)
	}

	return nil
}


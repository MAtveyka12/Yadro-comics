package service

type Service struct {
	WordsService WordsService
}

func NewService(wordsService WordsService) *Service {
	return &Service{
		WordsService: wordsService,
	}
}


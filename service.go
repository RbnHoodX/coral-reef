package main

type ReefService struct {
	samples map[int]Sample
	nextID  int
}

func NewReefService() *ReefService {
	return &ReefService{samples: make(map[int]Sample), nextID: 1}
}

func (s *ReefService) FindAll() []Sample {
	result := make([]Sample, 0, len(s.samples))
	for _, sample := range s.samples {
		result = append(result, sample)
	}
	return result
}

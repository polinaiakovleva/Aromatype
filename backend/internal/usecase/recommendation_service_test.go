package usecase

import (
	"context"
	"errors"
	"testing"

	"aromatype/internal/domain"
)

type mockPerfumeRepo struct {
	perfumes []domain.Perfume
	err      error
}

func (m *mockPerfumeRepo) GetAll(ctx context.Context) ([]domain.Perfume, error) {
	return m.perfumes, m.err
}
func (m *mockPerfumeRepo) GetPage(ctx context.Context, limit, offset int) ([]domain.Perfume, int, error) {
	return nil, 0, nil
}
func (m *mockPerfumeRepo) GetByID(ctx context.Context, id int) (domain.Perfume, error) {
	return domain.Perfume{}, nil
}
func (m *mockPerfumeRepo) Create(ctx context.Context, p domain.Perfume) (int, error) {
	return 0, nil
}
func (m *mockPerfumeRepo) Delete(ctx context.Context, id int) error {
	return nil
}

type mockRecommender struct {
	result domain.Profile
	err    error
}

func (m *mockRecommender) Recommend(ctx context.Context, survey domain.SurveyInput, candidates []domain.Perfume) (domain.Profile, error) {
	return m.result, m.err
}

func makePerfumes() []domain.Perfume {
	return []domain.Perfume{
		{ID: 1, Name: "Rose Dream", Gender: "женский", Accords: []string{"цветочный", "мускусный"}},
		{ID: 2, Name: "Cedar Man", Gender: "мужской", Accords: []string{"древесный", "пряный"}},
		{ID: 3, Name: "Neutral Musk", Gender: "унисекс", Accords: []string{"мускусный", "чистый"}},
		{ID: 4, Name: "Ocean Breeze", Gender: "женский", Accords: []string{"водяной", "свежий"}},
	}
}

func TestFilterCandidates_ByGender(t *testing.T) {
	all := makePerfumes()
	survey := domain.SurveyInput{Gender: "женский"}

	result := filterCandidates(all, survey)

	for _, p := range result {
		if p.Gender != "женский" && p.Gender != "унисекс" {
			t.Errorf("неожиданный гендер в результате: %s (товар: %s)", p.Gender, p.Name)
		}
	}
	if len(result) == 0 {
		t.Fatal("ожидали хотя бы один результат")
	}
}

func TestFilterCandidates_ByFamily(t *testing.T) {
	var all []domain.Perfume
	for i := 0; i < 20; i++ {
		all = append(all, domain.Perfume{
			ID:      i,
			Gender:  "женский",
			Accords: []string{"цветочный"},
		})
	}
	all = append(all, domain.Perfume{ID: 99, Gender: "женский", Accords: []string{"древесный"}})

	survey := domain.SurveyInput{
		Gender:   "женский",
		Families: []string{"Цветочные"},
	}

	result := filterCandidates(all, survey)

	for _, p := range result {
		if p.ID == 99 {
			t.Error("парфюм с древесным аккордом не должен попасть в результат")
		}
	}
}

func TestFilterCandidates_FallbackWhenTooFew(t *testing.T) {
	all := makePerfumes()
	survey := domain.SurveyInput{
		Gender:   "женский",
		Families: []string{"Цветочные"},
	}

	result := filterCandidates(all, survey)

	for _, p := range result {
		if p.Gender != "женский" && p.Gender != "унисекс" {
			t.Errorf("неожиданный гендер в fallback: %s", p.Gender)
		}
	}
}

func TestFilterCandidates_EmptyInput(t *testing.T) {
	filterCandidates([]domain.Perfume{}, domain.SurveyInput{Gender: "женский"})
}

func TestRecommend_InvalidSurvey(t *testing.T) {
	svc := NewRecommendationService(&mockPerfumeRepo{}, &mockRecommender{})

	_, err := svc.Recommend(context.Background(), domain.SurveyInput{})
	if err == nil {
		t.Fatal("ожидали ошибку валидации, но её нет")
	}
}

func TestRecommend_RepoError(t *testing.T) {
	repo := &mockPerfumeRepo{err: errors.New("db down")}
	svc := NewRecommendationService(repo, &mockRecommender{})

	survey := domain.SurveyInput{
		Gender: "женский", Occasion: "вечер", Season: "зима",
		Mood: "романтичный", Intensity: "средняя", Families: []string{"Цветочные"},
	}

	_, err := svc.Recommend(context.Background(), survey)
	if err == nil {
		t.Fatal("ожидали ошибку от репозитория")
	}
}

func TestRecommend_Success(t *testing.T) {
	repo := &mockPerfumeRepo{perfumes: makePerfumes()}
	recommender := &mockRecommender{
		result: domain.Profile{Description: "Цветочный профиль"},
	}
	svc := NewRecommendationService(repo, recommender)

	survey := domain.SurveyInput{
		Gender: "женский", Occasion: "вечер", Season: "зима",
		Mood: "романтичный", Intensity: "средняя", Families: []string{"Цветочные"},
	}

	profile, err := svc.Recommend(context.Background(), survey)
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if profile.Description == "" {
		t.Fatal("ожидали непустой профиль")
	}
}

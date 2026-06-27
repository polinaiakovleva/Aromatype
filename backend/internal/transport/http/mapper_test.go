package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"aromatype/internal/domain"
)

func TestHealth_Returns200(t *testing.T) {
	r := gin.New()
	r.GET("/health", Health)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDerefStr_Nil(t *testing.T) {
	if derefStr(nil) != "" {
		t.Error("expected empty string for nil pointer")
	}
}

func TestDerefStr_Value(t *testing.T) {
	s := "hello"
	if derefStr(&s) != "hello" {
		t.Error("expected hello")
	}
}

func TestPtrStr_Empty(t *testing.T) {
	if ptrStr("") != nil {
		t.Error("expected nil for empty string")
	}
}

func TestPtrStr_Value(t *testing.T) {
	p := ptrStr("world")
	if p == nil || *p != "world" {
		t.Error("expected pointer to world")
	}
}

func TestToPerfumeDTO(t *testing.T) {
	img := "https://img.example.com/1.jpg"
	desc := "A lovely scent"
	p := domain.Perfume{
		ID:          7,
		Name:        "Noir",
		Brand:       "XBrand",
		ImageURL:    &img,
		Description: &desc,
		Gender:      "унисекс",
		Price:       4999,
		Accords:     []string{"мускусный"},
		NotesTop:    []string{"бергамот"},
		NotesMiddle: []string{"роза"},
		NotesBase:   []string{"сандал"},
	}

	dto := toPerfumeDTO(p)

	if dto.ID != 7 || dto.Name != "Noir" || dto.Brand != "XBrand" {
		t.Error("basic fields mismatch")
	}
	if dto.ImageURL != img {
		t.Errorf("expected ImageURL=%s, got %s", img, dto.ImageURL)
	}
	if dto.Description != desc {
		t.Errorf("expected Description=%s, got %s", desc, dto.Description)
	}
	if len(dto.Accords) != 1 || dto.Accords[0] != "мускусный" {
		t.Error("accords mismatch")
	}
}

func TestToPerfumeDTO_NilPointers(t *testing.T) {
	p := domain.Perfume{Name: "Plain"}
	dto := toPerfumeDTO(p)
	if dto.ImageURL != "" || dto.Description != "" {
		t.Error("expected empty strings for nil pointer fields")
	}
}

func TestToPerfumeDTOs(t *testing.T) {
	perfumes := []domain.Perfume{
		{ID: 1, Name: "A"},
		{ID: 2, Name: "B"},
	}
	dtos := toPerfumeDTOs(perfumes)
	if len(dtos) != 2 {
		t.Errorf("expected 2 DTOs, got %d", len(dtos))
	}
	if dtos[0].Name != "A" || dtos[1].Name != "B" {
		t.Error("DTOs order or names mismatch")
	}
}

func TestFromPerfumeInputDTO(t *testing.T) {
	in := PerfumeInputDTO{
		Name:   "Blossom",
		Brand:  "BrandX",
		Gender: "женский",
		Price:  3500,
	}
	p := fromPerfumeInputDTO(in)
	if p.Name != "Blossom" || p.Brand != "BrandX" {
		t.Error("name or brand mismatch")
	}
	if string(p.Gender) != "женский" {
		t.Errorf("expected женский, got %s", p.Gender)
	}
	if p.ImageURL != nil || p.Description != nil {
		t.Error("expected nil pointers for empty string fields")
	}
}

func TestToSurveyResponseDTO(t *testing.T) {
	profile := domain.Profile{
		Description: "Цветочный профиль",
		Recommendations: []domain.Recommendation{
			{Perfume: domain.Perfume{ID: 1, Name: "Rose"}, Reason: "Вам подойдёт"},
		},
	}
	dto := toSurveyResponseDTO(profile)
	if dto.Profile != "Цветочный профиль" {
		t.Error("profile description mismatch")
	}
	if len(dto.Recommendations) != 1 || dto.Recommendations[0].Perfume.Name != "Rose" {
		t.Error("recommendations mismatch")
	}
}

func TestToCartResponseDTO(t *testing.T) {
	items := []domain.CartItem{
		{Perfume: domain.Perfume{ID: 5, Name: "Cedar"}, Quantity: 2},
	}
	dto := toCartResponseDTO(items)
	if len(dto.Items) != 1 {
		t.Errorf("expected 1 item, got %d", len(dto.Items))
	}
	if dto.Items[0].Quantity != 2 || dto.Items[0].Perfume.Name != "Cedar" {
		t.Error("cart item mismatch")
	}
}

func TestWebhook_Returns200(t *testing.T) {
	r := gin.New()
	h := NewOrderHandler(nil)
	r.POST("/webhook", h.Webhook)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader("{}"))
	req.Header.Set("X-Payment-Provider", "test-provider")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

package http

import (
	"github.com/gin-gonic/gin"

	"aromatype/internal/usecase"
)

type Handlers struct {
	Perfume        *PerfumeHandler
	Recommendation *RecommendationHandler
	Cart           *CartHandler
	Favorite       *FavoriteHandler
	Admin          *AdminHandler

	AuthVerifier usecase.AuthVerifier
	AdminSecret  string
}

func NewRouter(h Handlers) *gin.Engine {
	r := gin.Default()
	r.Use(CORS())

	api := r.Group("/api/v1")
	{
		api.GET("/health", Health)

		// Публичный каталог
		api.GET("/perfumes", h.Perfume.List)
		api.GET("/perfumes/:id", h.Perfume.Get)

		// Подбор по анкете
		api.POST("/survey", h.Recommendation.Survey)

		// Корзина и избранное 
		auth := api.Group("")
		auth.Use(TelegramAuth(h.AuthVerifier))
		{
			auth.GET("/cart", h.Cart.Get)
			auth.POST("/cart", h.Cart.Add)
			auth.POST("/cart/:id/increment", h.Cart.Increment)
			auth.POST("/cart/:id/decrement", h.Cart.Decrement)
			auth.DELETE("/cart/:id", h.Cart.Remove)

			auth.GET("/favorites", h.Favorite.Get)
			auth.POST("/favorites", h.Favorite.Add)
			auth.DELETE("/favorites/:id", h.Favorite.Remove)
		}
	}

	// Админские ручки
	admin := r.Group("/admin")
	admin.Use(AdminAuth(h.AdminSecret))
	{
		admin.POST("/perfumes", h.Admin.Create)
		admin.POST("/perfumes/bulk", h.Admin.Bulk)
		admin.GET("/perfumes", h.Admin.List)
		admin.DELETE("/perfumes/:id", h.Admin.Delete)
	}

	return r
}

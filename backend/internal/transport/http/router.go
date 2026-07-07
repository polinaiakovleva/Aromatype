package http

import (
	"github.com/gin-gonic/gin"

	"aromatype/internal/infrastructure/auth"
	"aromatype/internal/usecase"
)

type Handlers struct {
	Perfume        *PerfumeHandler
	Recommendation *RecommendationHandler
	Cart           *CartHandler
	Favorite       *FavoriteHandler
	Admin          *AdminHandler
	AromaType      *AromaTypeHandler

	AuthVerifier usecase.AuthVerifier
	AdminSecret  string

	WebAuth   *WebAuthHandler
	Order     *OrderHandler
	JWTSvc    *auth.Service
	WebOrigin string
}

func NewRouter(h Handlers) *gin.Engine {
	r := gin.Default()
	r.Use(CORS(h.WebOrigin))

	api := r.Group("/api/v1")
	{
		api.GET("/health", Health)

		// Публичный каталог
		api.GET("/perfumes", h.Perfume.List)
		api.GET("/perfumes/:id", h.Perfume.Get)

		// Подбор по анкете
		api.POST("/survey", h.Recommendation.Survey)

		// Корзина и избранное
		tmaAuth := api.Group("")
		tmaAuth.Use(TelegramAuth(h.AuthVerifier))
		{
			tmaAuth.GET("/cart", h.Cart.Get)
			tmaAuth.POST("/cart", h.Cart.Add)
			tmaAuth.POST("/cart/:id/increment", h.Cart.Increment)
			tmaAuth.POST("/cart/:id/decrement", h.Cart.Decrement)
			tmaAuth.DELETE("/cart/:id", h.Cart.Remove)

			tmaAuth.GET("/favorites", h.Favorite.Get)
			tmaAuth.POST("/favorites", h.Favorite.Add)
			tmaAuth.DELETE("/favorites/:id", h.Favorite.Remove)

			tmaAuth.POST("/aroma-type/survey", h.AromaType.Survey)
			tmaAuth.GET("/aroma-type", h.AromaType.Get)
		}
	}

	// Веб-маркетплейс
	web := r.Group("/api/web")
	{
		web.POST("/auth/telegram", h.WebAuth.Login)
		web.POST("/auth/tma", h.WebAuth.TMALogin)
		web.POST("/payments/webhook", h.Order.Webhook)

		protected := web.Group("")
		protected.Use(RequireWebAuth(h.JWTSvc))
		{
			protected.GET("/cart", h.Cart.Get)
			protected.POST("/cart", h.Cart.Add)
			protected.POST("/cart/:id/increment", h.Cart.Increment)
			protected.POST("/cart/:id/decrement", h.Cart.Decrement)
			protected.DELETE("/cart/:id", h.Cart.Remove)

			protected.GET("/favorites", h.Favorite.Get)
			protected.POST("/favorites", h.Favorite.Add)
			protected.DELETE("/favorites/:id", h.Favorite.Remove)

			protected.POST("/orders", h.Order.CreateOrder)
			protected.GET("/orders", h.Order.GetOrders)
			protected.DELETE("/orders/:id", h.Order.CancelOrder)
			protected.POST("/orders/:id/pay", h.Order.Pay)

			protected.POST("/aroma-type/survey", h.AromaType.Survey)
			protected.GET("/aroma-type", h.AromaType.Get)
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

package handlers
import(
	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"
	"github.com/avukadin/goapi/internal/handlers/middleware"
)

func Handler(r *chi.Mux){
	// global middleware
	r.Use(chimiddle.StripSlashes)

	r.Route("/account",func(router chi.Router){
		// middleware for /account rote
		router.Use(middleware.Authorization)
		router.Get("/coins",GetCoinBalance)
	})
}
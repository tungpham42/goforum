package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/accounts"
	"app/handlers/threads"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", threads.Index).Name("home")
	route.Get("/categories/{category}", threads.Category).Name("categories.show")

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/new-thread", threads.Create).Name("threads.create")
		route.Post("/threads", threads.Store).Name("threads.store")
		route.Post("/threads/{thread}/replies", threads.Reply).Name("replies.store")
		route.Delete("/threads/{thread}", threads.Destroy).Name("threads.destroy")
		route.Post("/logout", accounts.LogOut).Name("logout")
	})

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", accounts.ShowRegister).Name("register")
		route.Post("/register", accounts.Register)
		route.Get("/login", accounts.ShowLogin).Name("login")
		route.Post("/login", accounts.LogIn)
	})

	route.Get("/threads/{thread}", threads.Show).Name("threads.show")
}

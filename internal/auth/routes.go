package auth

import "github.com/gofiber/fiber/v2"

func Routes(app *fiber.App) {
	auth := app.Group("/auth")

	auth.Post("/register", RegisterHandler)
	auth.Post("/login", LoginHandler)
	auth.Post("/refresh", RefreshHandler)
	auth.Post("/logout", LogoutHandler)

}

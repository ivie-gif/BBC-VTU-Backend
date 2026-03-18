package main

import (
	"github.com/gofiber/fiber/v2"
)

// Creating a struct for User model
type User struct {
	Name string `json:"name"`
	Email string `json:"email"`
}

func main() {
	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "BBC-VTU server is running",
		})
	})


// Creating a route to handle POST requests for creating users
	app.Post ("/users", func(c *fiber.Ctx) error {
		// create a user variable and parse the request body into the User struct
		var user User

		// parse the request body into the User struct
		var err = c.BodyParser(&user); 
		// check if there was an error parsing the request body
		if err != nil {
			// if there was an error, return a 400 status code , map through the Json format and an error message
			return c.Status(400).JSON(fiber.Map{
				"error": "cannot parse JSON",
			})	
		}

		// if there was no error, return a 200 status code and a success message
		return c.JSON(fiber.Map{
			"message": "User created successfully",
			"data": user,
		})
	})
	app.Listen(":3000")
}
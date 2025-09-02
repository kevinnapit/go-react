package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

type Todo struct {
	ID 			int 	`json:"id"`
	Completed	bool 	`json:"completed"`
	Body		string 	`json:"body"`	
}

func main() {
	fmt.Println("Hello Worldd")
	app := fiber.New()

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")

	todos := []Todo{}
	/*
	Artinya: membuat variabel todos yang berisi daftar todo, dan saat aplikasi mulai, daftar ini masih kosong.

	Kenapa dipakai?
	Supaya kamu bisa menambah, menghapus, dan mengubah todo secara dinamis selama aplikasi berjalan.

	Contoh analogi:
	Bayangkan todos seperti daftar belanja yang masih kosong. Setiap kali ada permintaan untuk menambah todo, kamu tinggal menambah item ke daftar ini.

	Gotcha:
	Slice ini hanya ada selama aplikasi berjalan. Kalau aplikasi dimatikan, data akan hilang (belum ada penyimpanan permanen seperti database).

	*/

	app.Get("/api/todos", func(c *fiber.Ctx) error{
		return c.Status(200).JSON(todos)
	})

	// Create a todo
	app.Post("/api/todos", func(c *fiber.Ctx) error {
		todo := &Todo{}

		// BodyParser digunakan untuk mengambil dan mem-parsing data dari body request HTTP (misal: JSON) ke dalam struct 'todo'.
		// Ini memudahkan kita untuk langsung bekerja dengan data yang dikirim client tanpa harus mem-parsing manual.
		if err := c.BodyParser(todo); err != nil {
			return err
		}

		if todo.Body == "" {
			return c.Status(400).JSON(fiber.Map{"msg": "Todo body is required"})
		}

		todo.ID = len(todos) + 1
		todos = append(todos, *todo)

		return c.Status(201).JSON(todo)

	})

	// Update a todo
	app.Patch("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = true
				return c.Status(200).JSON(todos[i])
			}
		}

		return c.Status(404).JSON(fiber.Map{"error" : "Todo not found"})

	})

	// Delete a todo
	app.Delete("/api/todos/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i], todos[i+1:]...)
				return c.Status(200).JSON(fiber.Map{"succes": true})
			}
		}

		return c.Status(404).JSON(fiber.Map{"error": "Todo Not Found"})
	})

	log.Fatal(app.Listen(":" + PORT))
}	

package main

import (
	"CommentTree/controller"

	"github.com/labstack/echo"
)

func main() {
	e := echo.New()

	controller.CommentController(e)

	if err := e.Start(":8081"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

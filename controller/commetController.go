package controller

import (
	"CommentTree/models"
	"CommentTree/services"
	"strconv"

	"github.com/labstack/echo"
)

func CommentController(e *echo.Echo) {

	e.POST("/comments", func(c echo.Context) error {
		comment := new(models.Comment)
		if err := c.Bind(comment); err != nil {
			return c.String(400, "Uncorrect url")
		}
		go services.AddNewComment(*comment)
		return c.NoContent(200)
	})

	e.GET("/comments/:id", func(c echo.Context) error {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			return c.String(400, "uncorrect id")
		}
		result := services.GetCommentAndSub(id)
		return c.JSON(200, result)
	})

	e.DELETE("/comments/:id", func(c echo.Context) error {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			return c.String(400, "uncorrect id")
		}

		go services.DeleteCommetAndSub(id)

		return c.NoContent(200)
	})
}

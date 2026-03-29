package services

import (
	"CommentTree/models"
	"CommentTree/repository"
	"fmt"
)

// AddNewComment
func AddNewComment(comment models.Comment) {
	err := repository.AddComment(comment)
	if err != nil {
		fmt.Println(err)
	}
}

// GetCommentAndSub
func GetCommentAndSub(commentId int) []models.Comment {
	var result = make([]models.Comment, 0)

	result, err := repository.GetComment(commentId)

	if err != nil {
		fmt.Println(err)
		return []models.Comment{}
	}
	return result
}

func DeleteCommetAndSub(commentId int) {
	err := repository.DeleteComment(commentId)

	if err != nil {
		fmt.Println(err)
	}
}

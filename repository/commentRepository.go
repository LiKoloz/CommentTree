package repository

import (
	"CommentTree/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB = nil
var err error = nil

// AddComment
func AddComment(comment models.Comment) error {
	if db == nil {
		dsn := "host=postgresql user=demo_user password=user_password dbname=url_db port=5432 sslmode=disable TimeZone=Asia/Shanghai"
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			return err
		}
	}

	db.AutoMigrate(&models.Comment{})

	result := db.Create(&comment)

	return result.Error
}

// GetComment
func GetComment(commentId int) ([]models.Comment, error) {
	var comments []models.Comment

	err := db.Raw(`
		WITH RECURSIVE comment_tree AS (
			SELECT id, text, parent_id
			FROM comments
			WHERE id = ?
			UNION ALL
			SELECT c.id, c.text, c.parent_id
			FROM comments c
			INNER JOIN comment_tree ct ON c.parent_id = ct.id
		)
		SELECT * FROM comment_tree
	`, commentId).Scan(&comments).Error

	return comments, err
}

func DeleteComment(commentId int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var ids []int

		// Получаем все ID в поддереве
		if err := tx.Raw(`
            WITH RECURSIVE subtree AS (
                SELECT id FROM comments WHERE id = ?
                UNION ALL
                SELECT c.id FROM comments c
                INNER JOIN subtree s ON c.parent_id = s.id
            )
            SELECT id FROM subtree
        `, commentId).Scan(&ids).Error; err != nil {
			return err
		}

		if len(ids) == 0 {
			return nil
		}

		// Удаляем все найденные записи
		return tx.Where("id IN ?", ids).Delete(&models.Comment{}).Error
	})
}

package service

import (
	"context"
	"myapp/graph/model"
	"myapp/middleware"
	"myapp/tools"
	"time"

	"gorm.io/gorm"
)

func (s *Service) CommentCreate(ctx context.Context, input model.NewComment) (*model.Comment, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)

	comment := model.Comment{
		UserID:    getUser.ID,
		Content:   input.Content,
		ProdukID:  input.ProdukID,
		CreatedAt: time.Now().UTC(),
	}

	if input.Content == "" {
		err := tools.NewGqlError("Title and content is required", tools.GqlBadInput)
		return nil, err
	}
	if err := s.DB.Model(&comment).Create(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

func (s *Service) CommentUpdate(ctx context.Context, input model.UpdateComment) (*model.Comment, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)

	comment, err := s.CommentGetByID(ctx, input.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = tools.NewGqlError("Comment not found", tools.GqlNotFound)
			return nil, err
		} else {
			return nil, err
		}
	}

	if getUser.ID != comment.UserID {
		err = tools.NewGqlError("You don't have permission to edit this comment", tools.GqlForbidden)
		return nil, err
	}

	if err := s.DB.Model(&comment).Scopes(tools.IsDeletedAtNull).Where("id = ?", input.ID).Updates(map[string]interface{}{
		"content":    input.Content,
		"updated_at": time.Now().UTC(),
	}).Error; err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *Service) CommentDeleteByID(ctx context.Context, id int) (string, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)

	comment, err := s.CommentGetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = tools.NewGqlError("Comment not found", tools.GqlNotFound)
			return "Failed", err
		} else {
			return "Failed", err
		}
	}

	if getUser.ID != comment.UserID {
		err = tools.NewGqlError("You don't have permission to delete this comment", tools.GqlForbidden)
		return "Failed", err
	}

	if err := s.DB.Model(&comment).Scopes(tools.IsDeletedAtNull).Where("id = ?", id).Update("deleted_at", time.Now().UTC()).Error; err != nil {
		return "Failed", err
	}

	return "Success", nil
}

func (s *Service) CommentGetByID(ctx context.Context, id int) (*model.Comment, error) {
	var (
		comment model.Comment
	)

	if err := s.DB.Model(&comment).Scopes(tools.IsDeletedAtNull).Where("id = ?", id).First(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}

func (s *Service) CommentGetByProdukIDsMapped(ctx context.Context, ids []int) (map[int][]*model.Comment, error) {
	var (
		mapComment = make(map[int][]*model.Comment)
	)

	comments, err := s.CommentGetByProdukIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	for _, val := range comments {
		mapComment[val.ProdukID] = append(mapComment[val.ProdukID], val)
	}

	return mapComment, nil
}

func (s *Service) CommentGetByProdukIDs(ctx context.Context, ids []int) ([]*model.Comment, error) {

	var comments []*model.Comment

	if err := s.DB.WithContext(ctx).
		Scopes(tools.IsDeletedAtNull).
		Where("produk_id IN ?", ids).
		Find(&comments).Error; err != nil {
		return nil, err
	}

	return comments, nil
}

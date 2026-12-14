package service

import (
	"context"
	"myapp/graph/model"
	"myapp/middleware"
	"myapp/tools"
	"time"

	"gorm.io/gorm"
)

func (s *Service) ProdukCreate(ctx context.Context, input model.NewProduk) (*model.Produk, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)

	post := model.Produk{
		UserID:    getUser.ID,
		Nama:      input.Nama,
		Deskripsi: input.Deskripsi,
		Harga:     input.Harga,
		CreatedAt: time.Now().UTC(),
	}

	if input.Nama == "" || input.Deskripsi == "" {
		err := tools.NewGqlError("name and description is required", tools.GqlBadInput)
		return nil, err
	}

	if err := s.DB.Model(&post).Create(&post).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

func (s *Service) ProdukUpdate(ctx context.Context, input model.UpdateProduk) (*model.Produk, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)
	produk, err := s.ProdukGetByID(ctx, input.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = tools.NewGqlError("Produk not found", tools.GqlNotFound)
			return nil, err

		} else {
			return nil, err
		}
	}
	if getUser.ID != produk.UserID {
		err := tools.NewGqlError("You don't have permission to edit this post", tools.GqlForbidden)
		return nil, err
	}

	if err := s.DB.Model(&model.Produk{}).Scopes(tools.IsDeletedAtNull).Where("id = ?", input.ID).Updates(map[string]interface{}{
		"nama":       input.Nama,
		"deskripsi":  input.Deskripsi,
		"harga":      input.Harga,
		"updated_at": time.Now().UTC(),
	}).Error; err != nil {
		return nil, err
	}

	produk, err = s.ProdukGetByID(ctx, input.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = tools.NewGqlError("Post not found", tools.GqlNotFound)
			return nil, err

		} else {
			return nil, err
		}
	}

	return produk, nil
}

func (s *Service) ProdukDeleteByID(ctx context.Context, id int) (string, error) {
	var (
		getUser = middleware.AuthContext(ctx)
	)

	produk, err := s.ProdukGetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = tools.NewGqlError("Post not found", tools.GqlNotFound)
			return "Failed", err

		} else {
			return "Failed", err
		}
	}
	if getUser.ID != produk.UserID {
		err := tools.NewGqlError("You don't have permission to delete this post", tools.GqlForbidden)
		return "Failed", err
	}

	if err := s.DB.Model(&model.Produk{}).Scopes(tools.IsDeletedAtNull).Where("id = ?", id).Update("deleted_at", time.Now().UTC()).Error; err != nil {
		return "Failed", err
	}

	return "Success", nil
}

func (s *Service) ProdukGetAll(ctx context.Context) ([]*model.Produk, error) {
	var (
		produks []*model.Produk
	)

	if err := s.DB.Model(&produks).Scopes(tools.IsDeletedAtNull).Find(&produks).Error; err != nil {
		return nil, err
	}

	return produks, nil
}

func (s *Service) ProdukGetByID(ctx context.Context, id int) (*model.Produk, error) {
	var (
		produk model.Produk
	)

	if err := s.DB.Model(&produk).Scopes(tools.IsDeletedAtNull).Where("id = ?", id).First(&produk).Error; err != nil {
		return nil, err
	}

	return &produk, nil
}

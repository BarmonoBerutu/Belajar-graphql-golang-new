package dataloader

import (
	"context"
	"fmt"
	"log"
	"myapp/graph/model"
	"myapp/service"
	"myapp/tools"
	"net/http"
	"runtime/debug"
	"time"
)

type loadersString string

const (
	loadersKey = loadersString("dataloaders")

	maxBatch = 100
	wait     = 1 * time.Millisecond
)

type Loaders struct {
	UserPublicByID    UserPublicByIDLoader
	CommentByProdukID CommentByProdukIDLoader
}

func wrapFetch[K any, V any](fetch func(keys []K) ([]*V, []error)) func(keys []K) ([]*V, []error) {
	return func(keys []K) (results []*V, errs []error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("dataloader panic error: %+v\n", r)
				debug.PrintStack()

				errs = make([]error, len(keys))
				for i := range keys {
					errs[i] = fmt.Errorf("internal server error")
				}

				results = nil
			}
		}()

		return fetch(keys)
	}
}

func wrapFetchMany[K any, V any](fetch func(keys []K) ([][]*V, []error)) func(keys []K) ([][]*V, []error) {
	return func(keys []K) (results [][]*V, errs []error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("dataloader panic error: %+v\n", r)
				debug.PrintStack()

				errs = make([]error, len(keys))
				for i := range keys {
					errs[i] = fmt.Errorf("internal server error")
				}

				results = nil
			}
		}()

		return fetch(keys)
	}
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), loadersKey, &Loaders{
			UserPublicByID: UserPublicByIDLoader{
				maxBatch: maxBatch,
				wait:     wait,
				fetch: wrapFetch(func(ids []int) ([]*model.UserPublic, []error) {
					var (
						items = make([]*model.UserPublic, len(ids))
					)
					s := service.GetService()

					mapUsers, err := s.UserGetByIDsMapped(r.Context(), ids)
					if err != nil {
						err = tools.ToGqlError(err)
						errs := make([]error, len(ids))
						for i := range ids {
							errs[i] = err
						}
						return nil, errs
					}

					for i, id := range ids {
						user, found := mapUsers[id]
						if found {
							userPub := tools.ToUserPublic(*user)
							items[i] = &userPub
						} else {
							items[i] = nil
						}
					}
					return items, nil
				}),
			},
			CommentByProdukID: CommentByProdukIDLoader{
				maxBatch: maxBatch,
				wait:     wait,
				fetch: wrapFetchMany(func(ids []int) ([][]*model.Comment, []error) {
					var (
						items = make([][]*model.Comment, len(ids))
					)

					s := service.GetService()
					mapComments, err := s.CommentGetByProdukIDsMapped(r.Context(), ids)
					if err != nil {
						err = tools.ToGqlError(err)
						errs := make([]error, len(ids))
						for i := range ids {
							errs[i] = err
						}
						return nil, errs
					}

					for i, id := range ids {
						items[i] = mapComments[id]

						if items[i] == nil {
							items[i] = []*model.Comment{}
						}
					}

					return items, nil
				}),
			},
		})

		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func For(ctx context.Context) *Loaders {
	return ctx.Value(loadersKey).(*Loaders)
}

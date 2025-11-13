package usecases

import (
	"context"
	"status-service/internal/domain/entities"
	"sync"
)

type CreateRequest struct {
	AddressList []string
}

type CreateResponse struct {
	LinkList []entities.Link
	EntryNumber int
}

type CreateRepository interface {
	Create(ctx context.Context, attrs []entities.LinkAttrs, ents *[]entities.Link) (int, error)
}

type CreateLinkChecker interface {
	Check(ctx context.Context, url string) (bool, error)
}

type CreateService struct {
	repo CreateRepository
	checker CreateLinkChecker
}

func NewCreateService(repo CreateRepository, checker CreateLinkChecker) *CreateService	{
	return &CreateService{
		repo: repo,
		checker: checker,
	}
}

func (s *CreateService) Create(ctx context.Context, req CreateRequest) (CreateResponse, error) {
	const (
		statusAvailable  = "available"
		statusNotAvailable = "not available"
	)
	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)

	linkAttrsList := []entities.LinkAttrs{}
	wg.Add(len(req.AddressList))

	for _,addr := range(req.AddressList) {
		go func(addr string) {
			defer wg.Done()
			var status string
			ok, _ := s.checker.Check(ctx,addr)
			if ok {
				status = statusAvailable
			} else {status = statusNotAvailable}

			if ctx.Err() != nil {
				return
			}

			mu.Lock()
			linkAttrsList = append(linkAttrsList, entities.LinkAttrs{Address: addr, Status: status})
			mu.Unlock()
		}(addr)
	}

	wg.Wait()

	if err := ctx.Err(); err != nil {
		return CreateResponse{}, err
	}
	ents := []entities.Link{}
	entryNumber, err := s.repo.Create(ctx, linkAttrsList, &ents)
	if err != nil {
		return CreateResponse{}, err
	}

	return CreateResponse{LinkList: ents, EntryNumber: entryNumber}, nil
}

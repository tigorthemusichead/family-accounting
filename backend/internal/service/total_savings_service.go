package service

import (
	"context"
	"family-accounting/internal/models"
	"family-accounting/internal/repository"
	"fmt"
	"sync"
	"time"
)

type TotalSavingsServiceProvider interface {
	GetTotalSavings(ctx context.Context) (totalSavings *models.TotalSavings, err error)
	InvalidateCache()
	Shutdown() error
}

type TotalSavingsService struct {
	repo repository.GoogleSheetsRepositoryProvider

	cache      *models.TotalSavings
	cacheMux   sync.RWMutex
	cacheValid bool
	cacheTTL   time.Duration

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewTotalSavingsService(repo repository.GoogleSheetsRepositoryProvider) *TotalSavingsService {
	ctx, cancel := context.WithCancel(context.Background())
	service := &TotalSavingsService{
		repo:       repo,
		cache:      nil,
		cacheValid: false,
		cacheTTL:   10 * time.Minute,
		ctx:        ctx,
		cancel:     cancel,
	}
	service.wg.Add(1)
	go service.backgroundTask()

	return service
}

func (s *TotalSavingsService) Shutdown() error {
	fmt.Println("Shutting down total savings service...")

	s.cancel()
	s.wg.Wait()

	fmt.Println("Service shut down total savings complete")
	return nil
}

func (s *TotalSavingsService) backgroundTask() {
	ticker := time.NewTicker(s.cacheTTL)
	defer ticker.Stop()
	defer s.wg.Done()
	for {
		select {
		case <-ticker.C:
			fmt.Println("[Invalidating total savings cache on ticker]")
			s.InvalidateCache()
		case <-s.ctx.Done():
			return
		}
	}
}

func (s *TotalSavingsService) invalidateCache() {
	s.cacheMux.Lock()
	defer s.cacheMux.Unlock()

	fmt.Println("[Total Savings Service Cache] invalidated")
	s.cache = nil
	s.cacheValid = false
}

func (s *TotalSavingsService) InvalidateCache() {
	s.invalidateCache()
}

func (s *TotalSavingsService) GetTotalSavings(ctx context.Context) (totalSavings *models.TotalSavings, err error) {
	s.cacheMux.RLock()
	if s.cacheValid && s.cache != nil {
		s.cacheMux.RUnlock()
		fmt.Println("[Total Savings Service Cache HIT]")
		return s.cache, nil
	}
	s.cacheMux.RUnlock()
	fmt.Println("[Total Savings Service Cache MISS]")

	totalSavings, err = s.repo.GetTotalSavings(&ctx)
	if err != nil {
		return nil, err
	}
	s.cacheMux.Lock()
	s.cache = totalSavings
	s.cacheValid = true
	s.cacheMux.Unlock()

	return totalSavings, nil
}

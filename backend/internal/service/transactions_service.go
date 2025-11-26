package service

import (
	"context"
	"family-accounting/internal/models"
	"family-accounting/internal/repository"
	"fmt"
	"sync"
	"time"
)

type OperationType int

const (
	OperationRead OperationType = iota
	OperationWrite
)

type QueuedOperation struct {
	Type    OperationType
	Execute func() error
	Result  chan error
	Context context.Context
}

type TransactionsService struct {
	repository repository.GoogleSheetsRepositoryProvider

	cache      []*models.Transaction
	cacheMux   sync.RWMutex
	cacheValid bool
	cacheTTL   time.Duration

	opQueue             chan *QueuedOperation
	onCacheInvalidation func()

	writeMux sync.Mutex

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

type TransactionsServiceProvider interface {
	InvalidateCache()
	Shutdown() error
	GetTransactions(context.Context) ([]*models.Transaction, error)
	CreateTransaction(context.Context, *models.Transaction) error
	DeleteTransaction(context.Context, string) error
	UpdateTransaction(context.Context, *models.Transaction) error
}

func NewTransactionsService(repository repository.GoogleSheetsRepositoryProvider, onCacheInvalidation func()) *TransactionsService {
	ctx, cancel := context.WithCancel(context.Background())
	service := &TransactionsService{
		repository:          repository,
		cache:               make([]*models.Transaction, 0),
		cacheTTL:            10 * time.Minute,
		cacheMux:            sync.RWMutex{},
		cacheValid:          false,
		onCacheInvalidation: onCacheInvalidation,
		ctx:                 ctx,
		cancel:              cancel,
		opQueue:             make(chan *QueuedOperation, 100),
		writeMux:            sync.Mutex{},
	}
	service.wg.Add(1)
	go service.processQueue()

	return service
}

func (s *TransactionsService) processQueue() {
	ticker := time.NewTicker(s.cacheTTL)
	defer ticker.Stop()
	defer s.wg.Done()
	for {
		select {
		case <-ticker.C:
			fmt.Println("[Invalidating transactions cache on ticker]")
			s.InvalidateCache()
		case <-s.ctx.Done():
			return
		case op := <-s.opQueue:
			if op.Context.Err() != nil {
				op.Result <- op.Context.Err()
				continue
			}
			err := op.Execute()
			op.Result <- err
		}
	}
}

func (s *TransactionsService) invalidateCache() {
	s.cacheMux.Lock()
	defer s.cacheMux.Unlock()

	fmt.Println("[Transactions Service Cache] invalidated")
	s.cache = make([]*models.Transaction, 0)
	s.cacheValid = false
}

func (s *TransactionsService) InvalidateCache() {
	s.invalidateCache()
}

func (s *TransactionsService) Shutdown() error {
	fmt.Println("Shutting down service...")

	s.cancel()

	close(s.opQueue)

	s.wg.Wait()

	fmt.Println("Service shut down complete")
	return nil
}

func (s *TransactionsService) GetTransactions(ctx context.Context) ([]*models.Transaction, error) {
	s.cacheMux.RLock()
	if s.cacheValid && len(s.cache) > 0 {
		s.cacheMux.RUnlock()
		fmt.Println("[Transactions Service Cache HIT]")
		return s.cache, nil
	}
	s.cacheMux.RUnlock()
	fmt.Println("[Transactions Service Cache MISS]")

	transactions, err := s.repository.GetTransactions(&ctx)
	if err != nil {
		return nil, err
	}
	s.cacheMux.Lock()
	s.cache = make([]*models.Transaction, 0)
	s.cache = append(s.cache, transactions...)
	s.cacheValid = true
	s.cacheMux.Unlock()

	return transactions, nil
}

func (s *TransactionsService) CreateTransaction(ctx context.Context, transaction *models.Transaction) error {
	resultChan := make(chan error, 1)

	op := &QueuedOperation{
		Type:    OperationWrite,
		Context: ctx,
		Result:  resultChan,
		Execute: func() error {
			s.writeMux.Lock()
			defer s.writeMux.Unlock()

			fmt.Println("[Transactions Service Write] Executing append")
			_, err := s.repository.CreateTransaction(&ctx, transaction)
			if err != nil {
				return err
			}
			s.invalidateCache()
			s.onCacheInvalidation()
			return nil
		},
	}

	select {
	case s.opQueue <- op:
		return <-resultChan
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *TransactionsService) DeleteTransaction(ctx context.Context, transactionID string) error {
	resultChan := make(chan error, 1)
	op := &QueuedOperation{
		Type:    OperationWrite,
		Context: ctx,
		Result:  resultChan,
		Execute: func() error {
			s.writeMux.Lock()
			defer s.writeMux.Unlock()
			fmt.Println("[Transactions Service Write] Executing delete")
			err := s.repository.DeleteTransaction(&ctx, transactionID)
			if err != nil {
				return err
			}
			s.invalidateCache()
			s.onCacheInvalidation()
			return nil
		},
	}

	select {
	case s.opQueue <- op:
		return <-resultChan
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *TransactionsService) UpdateTransaction(ctx context.Context, transaction *models.Transaction) error {
	resultChan := make(chan error, 1)
	op := &QueuedOperation{
		Type:    OperationWrite,
		Context: ctx,
		Result:  resultChan,
		Execute: func() error {
			s.writeMux.Lock()
			defer s.writeMux.Unlock()

			fmt.Println("[Transactions Service Write] Executing update")
			_, err := s.repository.UpdateTransaction(&ctx, transaction)
			if err != nil {
				return err
			}
			s.invalidateCache()
			s.onCacheInvalidation()
			return nil
		},
	}

	select {
	case s.opQueue <- op:
		return <-resultChan
	case <-ctx.Done():
		return ctx.Err()
	}
}

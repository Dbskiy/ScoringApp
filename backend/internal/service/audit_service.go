package service

import (
	"context"
	"time"

	"ScoringApp/internal/model"
	"ScoringApp/internal/repository"
	"ScoringApp/internal/types"

	"github.com/google/uuid"
)

type AuditService struct {
	auditRepo *repository.AuditRepository
}

func NewAuditService(auditRepo *repository.AuditRepository) *AuditService {
	return &AuditService{
		auditRepo: auditRepo,
	}
}

func (s *AuditService) Log(
	ctx context.Context,
	userID *uuid.UUID,
	role *types.UserRole,
	action types.AuditAction,
	entityType types.AuditEntityType,
	entityID *uuid.UUID,
	result types.AuditResult,
) error {
	record := &model.AuditLog{
		ID:         uuid.New(),
		UserID:     userID,
		Role:       role,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Result:     result,
		CreatedAt:  time.Now(),
	}

	return s.auditRepo.Create(ctx, record)
}

func (s *AuditService) List(ctx context.Context) ([]*model.AuditLog, error) {
	return s.auditRepo.List(ctx)
}

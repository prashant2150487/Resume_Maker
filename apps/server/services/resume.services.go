package services

import (
	"context"
	"errors"
	"resume-maker/dto"
	"resume-maker/models"
	"resume-maker/repositories"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type ResumeService struct {
	Repository *repositories.ResumeRepository
}

func NewResumeService(
	repository *repositories.ResumeRepository,
) *ResumeService {
	return &ResumeService{
		Repository: repository,
	}
}

// get all resumes
func (s *ResumeService) FindAll(
	ctx context.Context,
	userID bson.ObjectID,
	page int64,
	limit int64,
) ([]models.Resume, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	skip := (page - 1) * limit

	return s.Repository.FindAll(ctx, userID, skip, limit)
}

// create resume

func (s *ResumeService) Create(
	ctx context.Context,
	userID bson.ObjectID,
	req dto.CreateResumeRequest,
) (*models.Resume, error) {

	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("resume title is required")
	}

	now := time.Now()

	resume := &models.Resume{
		ID:           bson.NewObjectID(),
		UserID:       userID,
		Title:        strings.TrimSpace(req.Title),
		PersonalInfo: req.PersonalInfo,
		Skills:       req.Skills,
		Experience:   req.Experience,
		Education:    req.Education,
		Projects:     req.Projects,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := s.Repository.Create(ctx, resume)
	if err != nil {
		return nil, err
	}

	return resume, nil
}

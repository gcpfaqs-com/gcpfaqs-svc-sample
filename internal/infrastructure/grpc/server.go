package gapi

import (
	"context"
	"errors"
	"gcpreplacemes-svc-replacemes/internal/domain/persistence"
	"gcpreplacemes-svc-replacemes/internal/domain/services"
	"gcpreplacemes-svc-replacemes/internal/domain/types"
	"time"

	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

type Server struct {
	UnimplementedReplacemeServiceServer
	repository persistence.ReplacemeRepository
}

func mapDomainError(err error, internalMsg string) error {
	switch {
	case errors.Is(err, types.ErrReplacemeAlreadyExists):
		return status.Errorf(codes.AlreadyExists, "Replaceme already exists: %v", err)
	case errors.Is(err, types.ErrReplacemeNotFound):
		return status.Errorf(codes.NotFound, "Replaceme not found: %v", err)
	case errors.Is(err, types.ErrInvalidStatus):
		return status.Errorf(codes.InvalidArgument, "invalid status: %v", err)
	case errors.Is(err, types.ErrInvalidTitle):
		return status.Errorf(codes.InvalidArgument, "invalid title: %v", err)
	case errors.Is(err, types.ErrInvalidContent):
		return status.Errorf(codes.InvalidArgument, "invalid content: %v", err)
	case errors.Is(err, types.ErrInvalidTags):
		return status.Errorf(codes.InvalidArgument, "invalid tags: %v", err)
	default:
		return status.Errorf(codes.Internal, "%s: %v", internalMsg, err)
	}
}
func NewServer(repository persistence.ReplacemeRepository) *Server {
	return &Server{
		repository: repository,
	}
}

func (s *Server) CreateReplaceme(ctx context.Context, req *CreateReplacemeRequest) (*CreateReplacemeResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Title == "" {
		return nil, types.ErrInvalidTitle
	}
	if req.Content == "" {
		return nil, types.ErrInvalidContent
	}
	if len(req.Tags) == 0 {
		return nil, types.ErrInvalidTags
	}
	if req.Poster == "" {
		return nil, types.ErrInvalidPoster
	}

	service := services.NewSaveReplacemeUseCase(s.repository)
	id, err := service.Do(req.Title, req.Content, req.Poster, req.Tags, time.Now(), time.Now())
	if err != nil {
		return nil, mapDomainError(err, "failed to create Replaceme")
	}

	return &CreateReplacemeResponse{
		Id: id,
	}, nil
}

func (s *Server) GetReplaceme(ctx context.Context, req *GetReplacemeRequest) (*GetReplacemeResponse, error) {
	if req == nil || req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	service := services.NewGetReplacemeUseCase(s.repository)
	Replaceme, err := service.Do(req.Id)
	if err != nil {
		return nil, mapDomainError(err, "failed to get Replaceme")
	}

	return &GetReplacemeResponse{
		Id:        Replaceme.ID.Value(),
		Title:     Replaceme.Title.Value(),
		Content:   Replaceme.Content.Value(),
		Tags:      Replaceme.Tags.Value(),
		Poster:    Replaceme.Poster.Value(),
		CreatedAt: Replaceme.CreatedAt.Format(time.RFC3339),
		UpdatedAt: Replaceme.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Server) UpdateReplaceme(ctx context.Context, req *UpdateReplacemeRequest) (*UpdateReplacemeResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Id == "" {
		return nil, types.ErrInvalidID
	}
	if req.Title == "" {
		return nil, types.ErrInvalidTitle
	}
	if req.Content == "" {
		return nil, types.ErrInvalidContent
	}
	if len(req.Tags) == 0 {
		return nil, types.ErrInvalidTags
	}
	if req.Poster == "" {
		return nil, types.ErrInvalidPoster
	}

	service := services.NewUpdateReplacemeUseCase(s.repository)
	err := service.Do(req.Id, req.Title, req.Content, req.Poster, req.Tags, time.Now(), time.Now())
	if err != nil {
		return nil, mapDomainError(err, "failed to update Replaceme")
	}

	return &UpdateReplacemeResponse{
		Updated: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Server) DeleteReplaceme(ctx context.Context, req *DeleteReplacemeRequest) (*DeleteReplacemeResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request: request is nil")
	}
	if req.Id == "" {
		return nil, types.ErrInvalidID
	}

	service := services.NewDeleteReplacemeUseCase(s.repository)
	err := service.Do(req.Id)
	if err != nil {
		return nil, mapDomainError(err, "failed to delete Replaceme")
	}

	return &DeleteReplacemeResponse{
		Deleted: time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Server) ListReplacemes(ctx context.Context, req *ListReplacemesRequest) (*ListReplacemesResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	service := services.NewListReplacemeUseCase(s.repository)
	Replacemes, err := service.Do()
	if err != nil {
		return nil, mapDomainError(err, "failed to list Replacemes")
	}

	items := make([]*Replaceme, 0, len(Replacemes))
	for _, t := range Replacemes {
		items = append(items, &Replaceme{
			Id:        t.ID.Value(),
			Title:     t.Title.Value(),
			Content:   t.Content.Value(),
			Tags:      t.Tags.Value(),
			Poster:    t.Poster.Value(),
			CreatedAt: t.CreatedAt.Format(time.RFC3339),
			UpdatedAt: t.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &ListReplacemesResponse{
		Replacemes: items,
	}, nil
}

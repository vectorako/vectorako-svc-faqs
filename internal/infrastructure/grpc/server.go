package pb

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"vectorako-svc-faqs/internal/application"
	"vectorako-svc-faqs/internal/domain/models"
	"vectorako-svc-faqs/internal/infrastructure/persistence"
)

type Server struct {
	UnimplementedFaqServiceServer

	createService application.CreateService
	updateService application.UpdateService
	deleteService application.DeleteService
	getService    application.GetService
	listService   application.ListService
}

func NewServer(
	createService application.CreateService,
	updateService application.UpdateService,
	deleteService application.DeleteService,
	getService application.GetService,
	listService application.ListService,
) *Server {
	return &Server{
		createService: createService,
		updateService: updateService,
		deleteService: deleteService,
		getService:    getService,
		listService:   listService,
	}
}

func (s *Server) Create(ctx context.Context, req *CreateFaqRequest) (*CreateFaqResponse, error) {
	if err := s.createService.Do(req.GetId(), req.GetSlug(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &CreateFaqResponse{Faq: faqToProto(model)}, nil
}

func (s *Server) Update(ctx context.Context, req *UpdateFaqRequest) (*UpdateFaqResponse, error) {
	if err := s.updateService.Do(req.GetId(), req.GetSlug(), req.GetDescription(), req.GetTags()); err != nil {
		return nil, grpcError(err)
	}

	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &UpdateFaqResponse{Faq: faqToProto(model)}, nil
}

func (s *Server) Delete(ctx context.Context, req *DeleteFaqRequest) (*DeleteFaqResponse, error) {
	if err := s.deleteService.Do(req.GetId()); err != nil {
		return nil, grpcError(err)
	}
	return &DeleteFaqResponse{Deleted: true}, nil
}

func (s *Server) Get(ctx context.Context, req *GetFaqRequest) (*GetFaqResponse, error) {
	model, err := s.getService.Do(req.GetId())
	if err != nil {
		return nil, grpcError(err)
	}
	return &GetFaqResponse{Faq: faqToProto(model)}, nil
}

func (s *Server) List(ctx context.Context, req *ListFaqsRequest) (*ListFaqsResponse, error) {
	items, err := s.listService.Do()
	if err != nil {
		return nil, grpcError(err)
	}

	response := &ListFaqsResponse{Faqs: make([]*Faq, 0, len(items))}
	for _, item := range items {
		response.Faqs = append(response.Faqs, faqToProto(item))
	}
	return response, nil
}

func faqToProto(model models.Faq) *Faq {
	return &Faq{
		Id:          model.Id,
		Slug:        model.Slug,
		Description: model.Description,
		Tags:        model.Tags,
		CreatedAt:   timestamppb.New(model.CreatedAt),
		UpdatedAt:   timestamppb.New(model.UpdatedAt),
	}
}

func grpcError(err error) error {
	if errors.Is(err, persistence.ErrNotFound) {
		return status.Error(codes.NotFound, err.Error())
	}
	return status.Error(codes.InvalidArgument, err.Error())
}

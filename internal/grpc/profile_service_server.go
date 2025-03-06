package grpc

import (
	"context"

	v1profiles "go.opentelemetry.io/proto/otlp/collector/profiles/v1development"

	"github.com/andremedeiros/inferno/internal/service"
)

type profileServiceServer struct {
	v1profiles.ProfilesServiceServer

	collectorService *service.Collector
}

func NewProfileServiceServer(collectorService *service.Collector) *profileServiceServer {
	return &profileServiceServer{collectorService: collectorService}
}

func (pss *profileServiceServer) Export(ctx context.Context, epsr *v1profiles.ExportProfilesServiceRequest) (*v1profiles.ExportProfilesServiceResponse, error) {
	return nil, pss.collectorService.ImportProfile(ctx, epsr)
}

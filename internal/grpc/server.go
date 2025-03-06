package grpc

import (
	"github.com/andremedeiros/inferno/internal/service"
	"google.golang.org/grpc"

	v1profiles "go.opentelemetry.io/proto/otlp/collector/profiles/v1development"
)

func NewServer(collector *service.Collector) *grpc.Server {
	srv := grpc.NewServer()
	v1profiles.RegisterProfilesServiceServer(srv, NewProfileServiceServer(collector))

	return srv
}

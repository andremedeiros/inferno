package main

import (
	"context"
	"net"

	"github.com/andremedeiros/inferno/internal/cmdutil"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
	"github.com/andremedeiros/inferno/internal/service"
	"github.com/andremedeiros/inferno/migration"
	v1collector "go.opentelemetry.io/proto/otlp/collector/profiles/v1development"
	"google.golang.org/grpc"
)

type profilesServiceServer struct {
	v1collector.ProfilesServiceServer

	profileService *service.Profile
}

func (pss *profilesServiceServer) Export(ctx context.Context, epsr *v1collector.ExportProfilesServiceRequest) (*v1collector.ExportProfilesServiceResponse, error) {
	if err := pss.profileService.Ingest(ctx, epsr.ResourceProfiles); err != nil {
		return nil, err
	}

	return &v1collector.ExportProfilesServiceResponse{}, nil
}

const uri = "postgres://andremedeiros@localhost/inferno_dev?sslmode=disable"

func main() {
	ctx := context.Background()

	db, err := cmdutil.DatabasePool(ctx, uri)
	if err != nil {
		panic(err)
	}

	if err := migration.Migrate(uri, false); err != nil {
		panic(err)
	}

	tx := postgres.NewTransactor(db)
	pr := postgres.NewProfile(db, db)
	sr := postgres.NewSample(db, db)
	lr := postgres.NewLocation(db, db)
	br := postgres.NewBinary(db, db)

	ps := service.NewProfile(tx, pr, sr, lr, br)

	lis, err := net.Listen("tcp", "0.0.0.0:11000")
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer()
	v1collector.RegisterProfilesServiceServer(grpcServer, &profilesServiceServer{profileService: ps})
	grpcServer.Serve(lis)
}

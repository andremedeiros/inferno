package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"github.com/joho/godotenv"

	"github.com/andremedeiros/inferno/internal/cmdutil"
	"github.com/andremedeiros/inferno/internal/grpc"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
	"github.com/andremedeiros/inferno/internal/service"
	"github.com/andremedeiros/inferno/migration"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	err = migration.Migrate(os.Getenv("DATABASE_WRITER_URL"), false)
	if err != nil {
		panic(err)
	}

	reader, err := cmdutil.DatabasePool(ctx, os.Getenv("DATABASE_READER_URL"))
	if err != nil {
		panic(err)
	}
	defer reader.Close()

	writer, err := cmdutil.DatabasePool(ctx, os.Getenv("DATABASE_WRITER_URL"))
	if err != nil {
		panic(err)
	}
	defer writer.Close()

	transactor := postgres.NewTransactor(writer)
	hostRepository := postgres.NewHost(reader, writer)
	executableRepository := postgres.NewExecutable(reader, writer)
	profileRepository := postgres.NewProfile(reader, writer)
	locationRepository := postgres.NewLocation(reader, writer)
	sampleRepository := postgres.NewSample(reader, writer)

	collector := service.NewCollector(transactor, hostRepository, executableRepository, profileRepository, locationRepository, sampleRepository)

	lis, err := net.Listen("tcp", "0.0.0.0:11000")
	if err != nil {
		panic(err)
	}

	fmt.Println("listening on 0.0.0.0:11000")

	srv := grpc.NewServer(collector)
	if err := srv.Serve(lis); err != nil {
		panic(err)
	}
}

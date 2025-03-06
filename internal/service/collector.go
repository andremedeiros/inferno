package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/collector/profiles/v1development"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

const (
	containerIDAttributeKey           = "container.id"
	frameTypeAttributeKey             = "profile.frame.type"
	hostnameAttributeKey              = "host.name"
	htlhashAttributeKey               = "process.executable.build_id.htlhash"
	processExecutablePathAttributeKey = "process.executable.path"
	processPidAttributeKey            = "process.pid"
	threadNameAttributeKey            = "thread.name"
)

type Collector struct {
	transactor repository.Transactor

	hostRepository       repository.Host
	executableRepository repository.Executable
	profileRepository    repository.Profile
	locationRepository   repository.Location
	sampleRepository     repository.Sample
}

func NewCollector(transactor repository.Transactor, hostRepository repository.Host, executableRepository repository.Executable, profileRepository repository.Profile, locationRepository repository.Location, sampleRepository repository.Sample) *Collector {
	return &Collector{
		transactor:           transactor,
		hostRepository:       hostRepository,
		executableRepository: executableRepository,
		profileRepository:    profileRepository,
		locationRepository:   locationRepository,
		sampleRepository:     sampleRepository,
	}
}

func (c *Collector) ImportProfile(ctx context.Context, pb *v1profiles.ExportProfilesServiceRequest) error {
	return c.transactor.WithTransaction(ctx, func(ctx context.Context) error {
		return c.importProfile(ctx, pb)
	})
}

func (c *Collector) importProfile(ctx context.Context, pb *v1profiles.ExportProfilesServiceRequest) error {
	for _, resourceProfile := range pb.GetResourceProfiles() {
		hostname := ""

		resource := resourceProfile.GetResource()
		for _, attribute := range resource.GetAttributes() {
			switch attribute.GetKey() {
			case hostnameAttributeKey:
				hostname = attribute.GetValue().GetStringValue()
			}
		}

		host, err := c.hostRepository.FindOrCreateByHostname(ctx, hostname)
		if err != nil {
			return err
		}

		for _, scopeProfile := range resourceProfile.GetScopeProfiles() {
			for _, scopedProfile := range scopeProfile.GetProfiles() {
				profile := &model.Profile{
					HostID:      host.ID,
					PeriodNanos: int(scopedProfile.GetPeriod()),
				}

				if err := c.profileRepository.Create(ctx, profile); err != nil {
					return err
				}

				for _, scopedSample := range scopedProfile.GetSample() {
					container := ""
					path := ""
					pid := 0
					threadName := ""

					for _, i := range scopedSample.GetAttributeIndices() {
						attr := scopedProfile.GetAttributeTable()[i]

						switch attr.GetKey() {
						case containerIDAttributeKey:
							container = attr.GetValue().GetStringValue()
						case processExecutablePathAttributeKey:
							path = attr.GetValue().GetStringValue()
						case processPidAttributeKey:
							pid = int(attr.GetValue().GetIntValue())
						case threadNameAttributeKey:
							threadName = attr.GetValue().GetStringValue()
						}
					}

					exe, err := c.executableRepository.FindOrCreateByHostIDAndPath(ctx, host.ID, path)
					if err != nil {
						return err
					}

					sample := &model.Sample{
						ProfileID:    profile.ID,
						ExecutableID: exe.ID,
						ContainerID:  container,
						ThreadName:   threadName,
						Hits:         len(scopedSample.GetTimestampsUnixNano()),
						PID:          pid,
					}

					i, offset := scopedSample.LocationsStartIndex, scopedSample.LocationsLength
					locations := scopedProfile.GetLocationTable()[i : i+offset]
					previousLocationID := uuid.Nil

					for i := len(locations) - 1; i >= 0; i-- {
						sampledLocation := locations[i]

						frameType := "unknown"
						htlhash := ""
						function := ""
						filename := ""
						line := 0

						for _, j := range sampledLocation.GetAttributeIndices() {
							attr := scopedProfile.GetAttributeTable()[j]

							if attr.GetKey() == frameTypeAttributeKey {
								frameType = attr.GetValue().GetStringValue()
							}
						}

						for _, locationLine := range sampledLocation.GetLine() {
							fun := scopedProfile.GetFunctionTable()[locationLine.GetFunctionIndex()]
							systemName := scopedProfile.GetStringTable()[fun.GetSystemNameStrindex()]

							filename = scopedProfile.GetStringTable()[fun.GetFilenameStrindex()]
							function = scopedProfile.GetStringTable()[fun.GetNameStrindex()]
							line = int(locationLine.GetLine())

							if filename == "" {
								filename = systemName
							}

							if filename == "" {
								switch frameType {
								case "kernel":
									filename = "<kernel>"
								default:
									filename = fmt.Sprintf("<frametype:%s>", frameType)
								}
							}
						}

						mapping := scopedProfile.GetMappingTable()[sampledLocation.GetMappingIndex()]
						if mapping.GetFilenameStrindex() > 0 {
							filename = scopedProfile.GetStringTable()[mapping.GetFilenameStrindex()]
						}

						for _, j := range mapping.GetAttributeIndices() {
							attr := scopedProfile.GetAttributeTable()[j]

							if attr.GetKey() == htlhashAttributeKey {
								htlhash = attr.GetValue().GetStringValue()
							}
						}

						location := &model.Location{
							ExecutableID: exe.ID,
							HTLHash:      htlhash,
							Address:      sampledLocation.GetAddress(),
							Folded:       sampledLocation.GetIsFolded(),
							FrameType:    model.FrameType(frameType),
							Filename:     filename,
							Line:         line,
							Function:     function,
							MemoryStart:  mapping.GetMemoryStart(),
							MemoryLimit:  mapping.GetMemoryLimit(),
							FileOffset:   mapping.GetFileOffset(),
						}

						if err := c.locationRepository.FindOrCreateByParentID(ctx, previousLocationID, location); err != nil {
							return err
						}

						previousLocationID = location.ID
					}

					sample.LocationID = previousLocationID

					if err := c.sampleRepository.Create(ctx, sample); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/profiles/v1development"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type Profile struct {
	transactor   repository.Transactor
	profileRepo  repository.Profile
	sampleRepo   repository.Sample
	locationRepo repository.Location
	binaryRepo   repository.Binary
}

func NewProfile(transactor repository.Transactor, profileRepo repository.Profile, sampleRepo repository.Sample, locationRepo repository.Location, binaryRepo repository.Binary) *Profile {
	return &Profile{
		transactor:   transactor,
		profileRepo:  profileRepo,
		sampleRepo:   sampleRepo,
		locationRepo: locationRepo,
		binaryRepo:   binaryRepo,
	}
}

func (ps *Profile) Ingest(ctx context.Context, rps []*v1profiles.ResourceProfiles) error {
	return ps.transactor.WithTransaction(ctx, func(ctx context.Context) error {
		for _, rp := range rps {
			for p, ss := range model.ProfilesFromResourceProfiles(rp) {
				if err := ps.profileRepo.Create(ctx, &p); err != nil {
					return fmt.Errorf("error creating profile: %w", err)
				}

				fmt.Println(len(ss))
				for _, s := range ss {
					s.ProfileID = p.ID

					b, err := ps.binaryRepo.GetByPath(ctx, s.Binary.Path)
					if err != nil {
						err := ps.binaryRepo.Create(ctx, &s.Binary)
						if err != nil {
							return fmt.Errorf("error creating binary: %w", err)
						}
						s.BinaryID = s.Binary.ID
					} else {
						s.BinaryID = b.ID
						s.Binary.ID = b.ID
					}

					parentID := uuid.Nil

					for i, l := range s.Locations {
						l.ParentID = parentID
						l.BinaryID = s.BinaryID

						if err := ps.locationRepo.GetOrCreate(ctx, &l); err != nil {
							return fmt.Errorf("error creating location: %w", err)
						}

						if i == 0 {
							s.LocationID = l.ID
						}

						parentID = l.ID
					}

					if err := ps.sampleRepo.Create(ctx, &s); err != nil {
						return fmt.Errorf("error creating sample: %w", err)
					}
				}
			}
		}

		return nil
	})
}

func (ps *Profile) GetCalculated(ctx context.Context, start time.Time, end time.Time) ([]model.CalculatedLocationNode, error) {
	ll, err := ps.profileRepo.GetCalculated(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("error getting calculated locations: %w", err)
	}

	parentLookup := make(map[uuid.UUID][]model.CalculatedLocation)
	for _, l := range ll {
		parentLookup[l.ParentID] = append(parentLookup[l.ParentID], l)
	}

	nodes := make([]model.CalculatedLocationNode, 0)

	rn := parentLookup[uuid.Nil]
	for _, n := range rn {
		nodes = append(nodes, model.CalculatedLocationNode{
			Location: n,
			Children: ps.buildLocationTree(parentLookup, n.Location.ID),
		})
	}

	return nodes, nil
}

func (ps *Profile) buildLocationTree(parentLookup map[uuid.UUID][]model.CalculatedLocation, id uuid.UUID) []model.CalculatedLocationNode {
	nodes := make([]model.CalculatedLocationNode, 0)

	rn := parentLookup[id]
	for _, n := range rn {
		nodes = append(nodes, model.CalculatedLocationNode{
			Location: n,
			Children: ps.buildLocationTree(parentLookup, n.Location.ID),
		})
	}

	return nodes
}

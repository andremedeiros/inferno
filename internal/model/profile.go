package model

import (
	"iter"

	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/profiles/v1development"
)

const (
	ProfileHostnameAttribute = "host.name"
	ProfileIPAddrAttribute   = "host.ip"
)

type ProfileType string

const (
	ProfileTypeCPU ProfileType = "cpu"
)

type ProfileUnit string

const (
	ProfileUnitNanoseconds ProfileUnit = "nanoseconds"
)

type Profile struct {
	ID uuid.UUID

	StartUnixNano uint64
	Period        int64

	Type ProfileType
	Unit ProfileUnit

	Hostname string
	IPAddr   string
}

func ProfilesFromResourceProfiles(pb *v1profiles.ResourceProfiles) iter.Seq2[Profile, []Sample] {
	return func(yield func(Profile, []Sample) bool) {
		hostname := "unknown"
		ipAddr := "unknown"

		res := pb.GetResource()
		if res != nil {
			for _, attr := range res.GetAttributes() {
				switch attr.GetKey() {
				case ProfileHostnameAttribute:
					hostname = attr.GetValue().GetStringValue()
				case ProfileIPAddrAttribute:
					ipAddr = attr.GetValue().GetStringValue()
				}
			}
		}

		for _, sp := range pb.GetScopeProfiles() {
			for _, p := range sp.GetProfiles() {
				profile := profileFromProto(p)
				profile.Hostname = hostname
				profile.IPAddr = ipAddr

				samples := make([]Sample, 0)
				for _, sp := range p.GetSample() {
					samples = append(samples, samplesFromProto(p, sp)...)
				}

				if !yield(profile, samples) {
					return
				}
			}
		}
	}
}

func profileFromProto(pb *v1profiles.Profile) Profile {
	pt := pb.StringTable[pb.GetPeriodType().GetTypeStrindex()]
	pu := pb.StringTable[pb.GetPeriodType().GetUnitStrindex()]

	return Profile{
		StartUnixNano: uint64(pb.GetTimeNanos()),
		Period:        pb.GetPeriod(),
		Type:          ProfileType(pt),
		Unit:          ProfileUnit(pu),
	}
}

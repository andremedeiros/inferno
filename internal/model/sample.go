package model

import (
	"iter"

	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/profiles/v1development"
)

const (
	SampleProcessIDAttribute = "process.pid"
)

type Sample struct {
	ID uuid.UUID

	ProfileID  uuid.UUID
	BinaryID   uuid.UUID
	LocationID uuid.UUID

	UnixNano  uint64
	ProcessID int

	Locations []Location
	Binary
}

func SamplesFromProfile(pb *v1profiles.Profile) iter.Seq[[]Sample] {
	return func(yield func([]Sample) bool) {
		samples := make([]Sample, 0)
		for _, sp := range pb.GetSample() {
			samples = append(samples, samplesFromProto(pb, sp)...)
			if !yield(nil) {
				return
			}
		}
	}
}

func samplesFromProto(ppb *v1profiles.Profile, spb *v1profiles.Sample) []Sample {
	samples := make([]Sample, 0)

	for _, ts := range spb.GetTimestampsUnixNano() {
		pid := 0

		for _, i := range spb.GetAttributeIndices() {
			attr := ppb.AttributeTable[i]

			switch attr.GetKey() {
			case SampleProcessIDAttribute:
				pid = int(attr.GetValue().GetIntValue())
			}
		}

		ll := locationsFromProto(ppb, spb)

		samples = append(samples, Sample{
			UnixNano:  ts,
			ProcessID: pid,
			Locations: ll,
			Binary:    binaryFromProto(ppb, spb),
		})
	}

	return samples
}

package model

import (
	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/profiles/v1development"
)

const ProcessExecutablePathAttribute = "process.executable.path"

type Binary struct {
	ID uuid.UUID

	Path string
	Hash string
}

func binaryFromProto(ppb *v1profiles.Profile, spb *v1profiles.Sample) Binary {
	path := "unknown"
	hash := "unknown"

	for _, i := range spb.GetAttributeIndices() {
		attr := ppb.AttributeTable[i]

		switch attr.GetKey() {
		case ProcessExecutablePathAttribute:
			path = attr.GetValue().GetStringValue()
		}
	}

	return Binary{
		Path: path,
		Hash: hash,
	}
}

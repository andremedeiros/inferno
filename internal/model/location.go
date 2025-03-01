package model

import (
	"github.com/google/uuid"
	v1profiles "go.opentelemetry.io/proto/otlp/profiles/v1development"
)

type Location struct {
	ID uuid.UUID

	ParentID uuid.UUID
	BinaryID uuid.UUID

	Filename string
	Function string
	Line     int
	Offset   int
}

func locationsFromProto(ppb *v1profiles.Profile, spb *v1profiles.Sample) []Location {
	start := spb.GetLocationsStartIndex()
	length := spb.GetLocationsLength()

	ll := ppb.GetLocationTable()[start : start+length]

	locations := make([]Location, 0)

	for _, l := range ll {
		filename, function, line := lineFromProto(ppb, l.GetLine())
		mapping := ppb.GetMappingTable()[l.GetMappingIndex()]

		locations = append(locations, Location{
			Filename: filename,
			Function: function,
			Line:     line,
			Offset:   int(mapping.GetFileOffset()),
		})
	}

	return locations
}

func lineFromProto(ppb *v1profiles.Profile, lpb []*v1profiles.Line) (string, string, int) {
	filename := "<unknown>"
	function := "<unknown>"
	lineNo := 0

	for _, line := range lpb {
		fun := ppb.FunctionTable[line.GetFunctionIndex()]
		filename = ppb.StringTable[fun.GetFilenameStrindex()]
		function = ppb.StringTable[fun.GetNameStrindex()]
		lineNo = int(line.GetLine())
	}

	return filename, function, lineNo
}

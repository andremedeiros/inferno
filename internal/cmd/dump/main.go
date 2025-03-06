package main

import (
	"fmt"
	"os"

	"go.opentelemetry.io/proto/otlp/collector/profiles/v1development"
	v1 "go.opentelemetry.io/proto/otlp/common/v1"
	"google.golang.org/protobuf/proto"
)

const (
	frameTypeAttribute = "profile.frame.type"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: dump <file>")
		os.Exit(1)
	}

	bb, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("could not read file", err)
		os.Exit(1)
	}

	epsr := &v1development.ExportProfilesServiceRequest{}
	if err := proto.Unmarshal(bb, epsr); err != nil {
		panic(err)
	}

	// bb, err = json.MarshalIndent(epsr, "", "|   ")
	// fmt.Println(string(bb))

	for _, resourceProfile := range epsr.GetResourceProfiles() {
		resource := resourceProfile.GetResource()
		for _, attribute := range resource.GetAttributes() {
			printAttribute(attribute, "Resource ")
		}

		fmt.Printf("Resource Dropped Attributes: %d\n", resource.GetDroppedAttributesCount())

		for _, scopeProfile := range resourceProfile.GetScopeProfiles() {
			for _, attribute := range scopeProfile.Scope.Attributes {
				printAttribute(attribute, "Scope Profile ")
			}

			scope := scopeProfile.GetScope()
			for _, attribute := range scope.GetAttributes() {
				printAttribute(attribute, "Scope ")
			}

			for _, profile := range scopeProfile.GetProfiles() {
				for _, attributeIndex := range profile.GetAttributeIndices() {
					attribute := profile.GetAttributeTable()[attributeIndex]
					printAttribute(attribute, "Profile ")
				}

				for _, sampleType := range profile.GetSampleType() {
					typ := profile.StringTable[sampleType.GetTypeStrindex()]
					unit := profile.StringTable[sampleType.GetUnitStrindex()]
					temporality := sampleType.GetAggregationTemporality().String()
					fmt.Printf("Profile Sample Type: %s, %s (%s)\n", typ, unit, temporality)

					sampleType.GetAggregationTemporality().String()
				}

				for _, commentIndex := range profile.GetCommentStrindices() {
					comment := profile.GetStringTable()[commentIndex]
					fmt.Printf("Profile Comment: %s\n", comment)
				}

				for _, sample := range profile.GetSample() {
					linkIndex := sample.GetLinkIndex()
					if linkIndex >= 0 && len(profile.GetLinkTable()) > 0 {
						link := profile.GetLinkTable()[linkIndex]
						fmt.Printf("Sample Link: %s\n", link)
					}

					for _, attributeIndex := range sample.AttributeIndices {
						attribute := profile.GetAttributeTable()[attributeIndex]
						printAttribute(attribute, "Sample ")
					}

					i, len := sample.LocationsStartIndex, sample.LocationsLength
					locations := profile.GetLocationTable()[i : i+len]
					for _, location := range locations {
						frameType := "unknown"

						fmt.Printf("Location: %d (folded: %t)\n", location.GetAddress(), location.GetIsFolded())
						for _, attributeIndex := range location.GetAttributeIndices() {
							attribute := profile.GetAttributeTable()[attributeIndex]
							printAttribute(attribute, "Location ")

							if attribute.GetKey() == frameTypeAttribute {
								frameType = attribute.Value.GetStringValue()
							}
						}

						mapping := profile.GetMappingTable()[*location.MappingIndex]
						fmt.Printf("\tMapping: {%d %d %d}\n", mapping.MemoryStart, mapping.MemoryLimit, mapping.FileOffset)

						for _, attributeIndex := range mapping.GetAttributeIndices() {
							attribute := profile.GetAttributeTable()[attributeIndex]
							printAttribute(attribute, "\t\t")
						}

						if mapping.FilenameStrindex > 0 {
							filename := profile.GetStringTable()[mapping.GetFilenameStrindex()]
							fmt.Printf("\t\tFilename: %s\n", filename)
						}

						for _, line := range location.GetLine() {
							function := profile.GetFunctionTable()[line.GetFunctionIndex()]
							filename := profile.GetStringTable()[function.GetFilenameStrindex()]
							name := profile.GetStringTable()[function.GetNameStrindex()]
							systemName := profile.GetStringTable()[function.GetSystemNameStrindex()]

							resolved := filename
							if resolved == "" {
								resolved = systemName
							}

							if resolved == "" {
								if frameType == "kernel" {
									resolved = "<kernel>"
								} else {
									resolved = fmt.Sprintf("<frametype:%s>", frameType)
								}
							}

							fmt.Printf("\t\tFunction: %s:%d %s\n", resolved, line.GetLine(), name)
						}
					}
				}
			}
		}
	}
}

func printAttribute(attribute *v1.KeyValue, prefix string) {
	switch value := attribute.Value.Value.(type) {
	case *v1.AnyValue_IntValue:
		fmt.Printf("%sInt Attribute: %s: %d\n", prefix, attribute.Key, value.IntValue)
	case *v1.AnyValue_StringValue:
		fmt.Printf("%sString Attribute: %s: %s\n", prefix, attribute.Key, value.StringValue)
	default:
		fmt.Printf("%sAttribute: %s: %v\n", prefix, attribute.Key, attribute.Value.String())
	}
}

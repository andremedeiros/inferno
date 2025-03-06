package model

import (
	"fmt"

	"github.com/google/uuid"
)

type FrameType string

const (
	JVMFrame    FrameType = "jvm"
	KernelFrame FrameType = "kernel"
	NativeFrame FrameType = "native"
)

type Location struct {
	ID           uuid.UUID
	ParentID     uuid.UUID
	ExecutableID uuid.UUID
	HTLHash      string
	Address      uint64
	Folded       bool
	FrameType    FrameType
	Filename     string
	Line         int
	Function     string
	MemoryStart  uint64
	MemoryLimit  uint64
	FileOffset   uint64
}

func (l *Location) String() string {
	switch l.FrameType {
	case NativeFrame:
		return fmt.Sprintf("%s+0x%d", l.Filename, l.FileOffset)
	case KernelFrame:
		return fmt.Sprintf("<kernel>+0x%d %s", l.MemoryStart, l.Function)
	default:
		return fmt.Sprintf("%s:%d %s", l.Filename, l.Line, l.Function)
	}
}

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
	ID           uuid.UUID `json:"id"`
	ParentID     uuid.UUID `json:"parentId"`
	ExecutableID uuid.UUID `json:"executableId"`
	HTLHash      string    `json:"htlHash"`
	Address      uint64    `json:"address"`
	Folded       bool      `json:"folded"`
	FrameType    FrameType `json:"frameType"`
	Filename     string    `json:"filename"`
	Line         int       `json:"line"`
	Function     string    `json:"function"`
	MemoryStart  uint64    `json:"memoryStart"`
	MemoryLimit  uint64    `json:"memoryLimit"`
	FileOffset   uint64    `json:"fileOffset"`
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

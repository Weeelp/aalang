package isa

const (
	PortInData  = 0
	PortOutData = 1

	VectorReset = 0
	VectorIRQ   = 4

	// DataMemSize is the total byte size of the data memory.
	DataMemSize = 8192
	// StackSize is the maximum size of the downward-growing stack.
	StackSize = 4096
	// StackStart is the initial top boundary of the stack.
	StackStart = DataMemSize
)

package bytecode

type OpCode uint8

const (
	OpCodeNOP OpCode = iota

	/* zero operand instructions */
	OpCodeHalt        // OpCodeHalt signifies a halt instruction
	OpCodePushNodePtr // Pushes our current node ptr onto the stack
	OpCodePopNodePtr  // pops the node stack into current ptr

	/* single operand instructions */
	OpCodeStepObject // step into an object
	OpCodeStepArray  // step into an array
	OpCodePushValue  // pushes a value onto the value stack
	OpCodePopValue   // pops a value from the value stack
	OpCodeDeref      // deferences a pointer to a value stack element
)

type Instruction struct {
	Op      OpCode
	Operand any
}

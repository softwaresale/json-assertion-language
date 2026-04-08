package vm

import (
	"context"
	"fmt"

	"github.com/softwaresale/json-assertion-language/internal/elemtree"
	"github.com/softwaresale/json-assertion-language/internal/util"
	"github.com/softwaresale/json-assertion-language/pkg/bytecode"
)

type VirtualMachine struct {
	elementTree *elemtree.Tree               // elementTree is the actual element tree we are navigating
	currentPtr  elemtree.NodePtr             // the node we are currently looking at
	ptrStack    util.Stack[elemtree.NodePtr] // ptrStack contains our traversal pointer history
	instPtr     int                          // instPtr points to the current instruction
	done        bool                         // when set, execution is done
	success     bool                         // determines if program executed successfullly
}

func New(tree *elemtree.Tree) *VirtualMachine {
	var ptrStack util.Stack[elemtree.NodePtr]
	return &VirtualMachine{
		elementTree: tree,
		currentPtr:  elemtree.NodePtr(0),
		ptrStack:    ptrStack,
		instPtr:     0,
		done:        false,
	}
}

func (vm *VirtualMachine) Execute(ctx context.Context, program bytecode.Program) (ExecutionResult, error) {
	// as long as we are not done, find an instruction and execute it
	for !vm.done {
		inst := program.Insts[vm.instPtr]
		vm.executeInstruction(inst)
	}

	return ExecutionResult{
		Okay: vm.success,
	}, nil
}

func (vm *VirtualMachine) executeInstruction(inst bytecode.Instruction) {
	switch inst.Op {
	case bytecode.OpCodeNOP:
	case bytecode.OpCodeHalt:
		vm.executeHalt(inst.Operand)
	case bytecode.OpCodePushNodePtr:
		vm.executePushNodePtr()
	case bytecode.OpCodePopNodePtr:
		vm.executePopNodePtr()
	case bytecode.OpCodeStepObject:
		vm.executeStepObject(inst.Operand)
	default:
		panic(fmt.Sprintf("unexpected bytecode.OpCode: %#v", inst.Op))
	}
}

// zero operand instructions

func (vm *VirtualMachine) executeHalt(operand any) {

	vm.success = operand.(bool)

	vm.done = true
}

func (vm *VirtualMachine) executePushNodePtr() {
	vm.ptrStack.Push(vm.currentPtr)
}

func (vm *VirtualMachine) executePopNodePtr() {
	vm.currentPtr = vm.ptrStack.Pop()
}

func (vm *VirtualMachine) executeStepObject(op any) {

	objectIndex := vm.elementTree.Nodes[vm.currentPtr].(elemtree.IndexNode[elemtree.ObjectIndex, string])

	key := op.(string)

	indexNode, exists := objectIndex.Lookup(key)
	if !exists {
		// TODO fail with some kind of error....
		panic("could not index object")
	}

	vm.currentPtr = indexNode.Ptr()
}

func (vm *VirtualMachine) executeStepArray(op any) {
	arrayIndex := vm.elementTree.Nodes[vm.currentPtr].(elemtree.IndexNode[elemtree.ArrayIndex, int])

	key := op.(int)

	indexNode, exists := arrayIndex.Lookup(key)
	if !exists {
		// TODO fail with some kind of error....
		panic("could not index array")
	}

	vm.currentPtr = indexNode.Ptr()
}

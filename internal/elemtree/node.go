package elemtree

import (
	"fmt"
	"strconv"
	"strings"
)

type NodePtr int

// Node represents a Node in the tree can be either an index table or a leaf value
type Node interface {
	Children() []NodePtr // Children gets a list of children nodes pointed at, or empty if leaf node
	Debug() string
}

type NullNode struct{}

func (n *NullNode) Children() []NodePtr {
	return nil
}

func (n *NullNode) Debug() string {
	return "null"
}

type BoolNode struct {
	Value bool
}

func (b *BoolNode) Children() []NodePtr {
	return nil
}

func (b *BoolNode) Debug() string {
	return strconv.FormatBool(b.Value)
}

type StringNode struct {
	Value string
}

func (n *StringNode) Children() []NodePtr {
	return nil
}

func (n *StringNode) Debug() string {
	return strconv.Quote(n.Value)
}

type IntNode struct {
	Value int
}

func (n *IntNode) Children() []NodePtr {
	return nil
}

func (n *IntNode) Debug() string {
	return strconv.FormatInt(int64(n.Value), 10)
}

type FloatNode struct {
	Value float64
}

func (f *FloatNode) Children() []NodePtr {
	return nil
}

func (f *FloatNode) Debug() string {
	return strconv.FormatFloat(f.Value, 'e', 4, 64)
}

type IndexElement interface {
	Ptr() NodePtr
}

type IndexNode[T IndexElement, K comparable] interface {
	Node
	Push(idx T)
	Lookup(key K) (T, bool)
}

type ObjectIndexNode map[string]ObjectIndex

type ObjectIndex struct {
	Key      string
	PointsAt NodePtr
}

func (o ObjectIndex) Ptr() NodePtr {
	return o.PointsAt
}

func (o *ObjectIndexNode) Children() []NodePtr {
	children := make([]NodePtr, len(*o))
	idx := 0
	for _, objectIndex := range *o {
		children[idx] = objectIndex.Ptr()
		idx++
	}

	return children
}

func (o *ObjectIndexNode) Push(idx ObjectIndex) {
	(*o)[idx.Key] = idx
}

func (o *ObjectIndexNode) Debug() string {
	keys := make([]string, 0, len(*o))
	for key, value := range *o {
		keys = append(keys, fmt.Sprintf("%s -> %04d", key, value.Ptr()))
	}

	return fmt.Sprintf("[ %s ]", strings.Join(keys, "  "))
}

func (o *ObjectIndexNode) Lookup(key string) (ObjectIndex, bool) {
	node, ok := (*o)[key]
	return node, ok
}

type ArrayIndexNode []ArrayIndex

type ArrayIndex struct {
	Offset   int
	PointsAt NodePtr
}

func (a ArrayIndex) Ptr() NodePtr {
	return a.PointsAt
}

func (a *ArrayIndexNode) Children() []NodePtr {
	children := make([]NodePtr, len(*a))
	for idx := range *a {
		children[idx] = (*a)[idx].Ptr()
	}

	return children
}

func (a *ArrayIndexNode) Push(idx ArrayIndex) {
	*a = append(*a, idx)
}

func (a *ArrayIndexNode) Lookup(key int) (ArrayIndex, bool) {
	if len(*a) >= key {
		return ArrayIndex{}, false
	}

	return (*a)[key], true
}

func (a *ArrayIndexNode) Debug() string {
	entries := make([]string, 0, len(*a))

	for idx, entry := range *a {
		entries = append(entries, fmt.Sprintf("%d -> %04d", idx, entry.Ptr()))
	}

	return fmt.Sprintf("[ %s ]", strings.Join(entries, "  "))
}

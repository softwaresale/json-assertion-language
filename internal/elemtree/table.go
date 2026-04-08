package elemtree

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/softwaresale/json-assertion-language/internal/util"
)

type Tree struct {
	Nodes []Node
}

func Build(content io.Reader) (*Tree, error) {

	decoder := json.NewDecoder(content)
	decoder.UseNumber()

	var jsonValue any
	if err := decoder.Decode(&jsonValue); err != nil {
		return nil, fmt.Errorf("json decode: %w", err)
	}

	var traversalStack util.Stack[traversalNode]

	traversalStack.Push(traversalNode{
		parentIdx: -1,
		jsonValue: jsonValue,
	})

	nodes := make([]Node, 0)

	for {
		if traversalStack.Empty() {
			break
		}

		node := traversalStack.Pop()

		currentNodePtr := NodePtr(len(nodes))

		// attach this node to the parent node
		switch node.parentRef.kind {
		case parentRefTypeObject:
			parent := nodes[node.parentIdx]
			parentObjectIndex := parent.(IndexNode[ObjectIndex, string])
			parentObjectIndex.Push(ObjectIndex{
				Key:      node.parentRef.parentKey,
				PointsAt: currentNodePtr,
			})

		case parentRefTypeArray:
			parent := nodes[node.parentIdx]
			parentArrayIndex := parent.(IndexNode[ArrayIndex, int])
			parentArrayIndex.Push(ArrayIndex{
				Offset:   node.parentRef.parentIndex,
				PointsAt: currentNodePtr,
			})
		}

		// actually emit a node
		switch typedJsonValue := node.jsonValue.(type) {
		case map[string]any:
			objectIdx := make(ObjectIndexNode)
			nodes = append(nodes, &objectIdx)

			for key, value := range typedJsonValue {
				traversalStack.Push(traversalNode{
					parentIdx: currentNodePtr,
					parentRef: parentRef{
						kind:      parentRefTypeObject,
						parentKey: key,
					},
					jsonValue: value,
				})
			}

		case []any:
			arrayIdx := make(ArrayIndexNode, 0)
			nodes = append(nodes, &arrayIdx)

			for sliceIdx := range typedJsonValue {
				traversalStack.Push(traversalNode{
					parentIdx: currentNodePtr,
					parentRef: parentRef{
						kind:        parentRefTypeArray,
						parentIndex: sliceIdx,
					},
					jsonValue: typedJsonValue[sliceIdx],
				})
			}

		case nil:
			nodes = append(nodes, &NullNode{})
		case bool:
			nodes = append(nodes, &BoolNode{
				Value: typedJsonValue,
			})
		case string:
			nodes = append(nodes, &StringNode{
				Value: typedJsonValue,
			})
		case json.Number:
			if intValue, err := typedJsonValue.Int64(); err == nil {
				nodes = append(nodes, &IntNode{
					Value: int(intValue),
				})
			} else if floatValue, err := typedJsonValue.Float64(); err == nil {
				nodes = append(nodes, &FloatNode{
					Value: floatValue,
				})
			} else {
				panic("unable to deserialize number")
			}
		}
	}

	return &Tree{
		Nodes: nodes,
	}, nil
}

func (t *Tree) Render(sink io.Writer) {
	for idx, node := range t.Nodes {
		fmt.Fprintf(sink, "%04d\t%s\n", idx, node.Debug())
	}
}

type traversalNode struct {
	parentIdx NodePtr
	parentRef parentRef
	jsonValue any
}

type parentRef struct {
	kind        parentRefType
	parentKey   string
	parentIndex int
}

type parentRefType uint8

const (
	parentRefTypeNone parentRefType = iota
	parentRefTypeObject
	parentRefTypeArray
)

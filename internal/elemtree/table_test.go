package elemtree_test

import (
	"strings"
	"testing"

	"github.com/softwaresale/json-assertion-language/internal/elemtree"
	"github.com/stretchr/testify/assert"
)

func Test_Build_buildsSimpleValue(t *testing.T) {
	contentReader := strings.NewReader(`"string literal"`)

	tree, err := elemtree.Build(contentReader)
	assert.NoError(t, err)

	assert.Len(t, tree.Nodes, 1)

	firstNode := tree.Nodes[0]

	switch stringNode := firstNode.(type) {
	case *elemtree.StringNode:
		assert.Equal(t, "string literal", stringNode.Value, "incorrect literal value")
	default:
		assert.Failf(t, "unexpected node type", "expected string node, but got %v", firstNode)
	}
}

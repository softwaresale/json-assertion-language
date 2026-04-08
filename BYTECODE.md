
# Virtual Machine Design

JAL runs in a simple virtual machine. A machine consists of:
- *An element tree*: a multi-level element tree maintains an abstract tree data structure to represent the JSON structure. This element tree is divorced from syntax, so it could in theory support other syntaxes (XML, Yaml)
- *A position pointer stack*: the stack shows where we are in the element tree. The top of the stack represents where we currently are
- *A value stack*: used for storing local variables and such

## Element tree design
The element tree is a tree data structure that represents a hierarchical tree object. For example, the following json object:

```json
{
  "value": "leaf value",
  "person": {
    "name": "Charlie",
    "age": 24
  },
  "attributes": [
    "programmer",
    "software engineer"
  ],
  "labels": [
    {
      "value": "age",
      "label": "Age"
    },
    {
      "value": "href",
      "label": "Some link"
    }
  ]
}
```

would get transformed into:
```
0000: ["value" -> 0001, "person" -> 0002, "attributes" -> 0005, "labels" -> 0008]
0001: "leaf value"
0002: ["name" -> 0003, "age" -> 0004]
0003: "Charlie"
0004: 24
0005: [0 -> 0006, 1 -> 0007]
0006: "programmer"
0007: "software engineer"
0008: [0 -> 0009, 1 -> 0012]
0009: [ "value" -> 0010, "label" -> 0011 ]
0010: "age"
0011: "Age"
0012: [ "value" -> 0013, "label" -> 0014 ]
0013: "href"
0014: "Some link"
```

Every level can be one of three types:
- A leaf node: contains a primitive value
- An index table: contains a collection of "indicies" that point out to other levels in the table. The index can be either numeric for arrays, or strings for objects

The value at the start is an element tree pointer. Going to 0004 po9ints at $.labels. If i wanted to recall that value, I could recursively read out all children.

## Element pointer design


# Instruction Set

## Halt
`halt` halts the vm.




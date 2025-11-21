package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const (
	separator = "+"
)

type Hasher interface {
	comparable
	String() string
}

type Node[T Hasher] struct {
	key   string
	value string
	left  *Node[T]
	right *Node[T]
	data  T
}

type MTree[T Hasher] struct {
	root *Node[T]
}

func hash(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (m *MTree[T]) Build(values []T) {
	if len(values) == 0 {
		m.root = nil
		return
	}

	if len(values) == 1 {
		m.root = &Node[T]{
			value: hash(values[0].String()),
			key:   values[0].String(),
			data:  values[0],
		}
		return
	}

	resize := len(values)%2 != 0
	nodes := make([]*Node[T], len(values)+btoi(resize))

	for i := range values {
		nodes[i] = &Node[T]{
			value: hash(values[i].String()),
			key:   values[i].String(),
			data:  values[i],
		}
	}

	if resize {
		nodes[len(nodes)-1] = &Node[T]{
			value: nodes[len(nodes)-2].value,
			key:   nodes[len(nodes)-2].key,
			data:  nodes[len(nodes)-2].data,
		}
	}

	m.root = m.buildRecursive(nodes)
}

func (m *MTree[T]) buildRecursive(nodes []*Node[T]) *Node[T] {
	if len(nodes) == 1 {
		return nodes[0]
	}

	if len(nodes) == 2 {
		return &Node[T]{
			key:   fmt.Sprintf("%s%s%s", nodes[0].key, separator, nodes[1].key),
			value: hash(nodes[0].value + nodes[1].value),
			left:  nodes[0],
			right: nodes[1],
		}
	}

	mid := len(nodes) / 2
	left := m.buildRecursive(nodes[:mid])
	right := m.buildRecursive(nodes[mid:])

	return &Node[T]{
		key:   fmt.Sprintf("%s%s%s", left.key, separator, right.key),
		value: hash(left.value + right.value),
		left:  left,
		right: right,
	}
}

func (m *MTree[T]) Print() {
	m.printRecursive(m.root, 0)
}

func (m *MTree[T]) printRecursive(node *Node[T], level int) {
	if node == nil {
		return
	}

	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	fmt.Printf("%sKey: %s\n", indent, node.key)
	fmt.Printf("%sHash: %s\n", indent, node.value[:16]+"...")
	if node.left == nil && node.right == nil {
		fmt.Printf("%sData: %v\n", indent, node.data)
	}

	if node.left != nil || node.right != nil {
		m.printRecursive(node.left, level+1)
		m.printRecursive(node.right, level+1)
	}
}

func (m *MTree[T]) GetRootHash() string {
	if m.root == nil {
		return ""
	}
	return m.root.value
}

func (m *MTree[T]) Verify() bool {
	if m.root == nil {
		return true
	}
	return m.verifyRecursive(m.root)
}

func (m *MTree[T]) verifyRecursive(node *Node[T]) bool {
	if node.left == nil && node.right == nil {
		return node.value == hash(node.data.String())
	}

	if node.left == nil || node.right == nil {
		return false
	}

	expectedHash := hash(node.left.value + node.right.value)
	if node.value != expectedHash {
		return false
	}

	return m.verifyRecursive(node.left) && m.verifyRecursive(node.right)
}

package main

import (
	"fmt"
	"testing"
)

func TestMerkleTreeGeneric(t *testing.T) {
	t.Run("EmptyTree", testEmptyTreeGeneric)
	t.Run("SingleElement", testSingleElementGeneric)
	t.Run("TwoElements", testTwoElementsGeneric)
	t.Run("EvenNumberOfElements", testEvenNumberOfElementsGeneric)
	t.Run("OddNumberOfElements", testOddNumberOfElementsGeneric)
	t.Run("HashConsistency", testHashConsistencyGeneric)
	t.Run("TreeStructure", testTreeStructureGeneric)
	t.Run("VerifyIntegrity", testVerifyIntegrity)
}

func testEmptyTreeGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	tree.Build([]StringType{})

	if tree.root != nil {
		t.Errorf("Expected nil root for empty tree, got %v", tree.root)
	}
}

func testSingleElementGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"hello"}
	tree.Build(data)

	expectedHash := hash("hello")

	if tree.root == nil {
		t.Fatal("Root should not be nil for single element")
	}

	if tree.root.value != expectedHash {
		t.Errorf("Expected hash %s, got %s", expectedHash, tree.root.value)
	}

	if tree.root.key != "hello" {
		t.Errorf("Expected key 'hello', got '%s'", tree.root.key)
	}

	if tree.root.left != nil || tree.root.right != nil {
		t.Error("Single element should not have children")
	}

	if tree.root.data != "hello" {
		t.Errorf("Expected data 'hello', got '%v'", tree.root.data)
	}
}

func testTwoElementsGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"data1", "data2"}
	tree.Build(data)

	if tree.root == nil {
		t.Fatal("Root should not be nil for two elements")
	}

	if tree.root.left == nil || tree.root.right == nil {
		t.Fatal("Two elements tree should have both children")
	}

	leftHash := hash("data1")
	rightHash := hash("data2")

	if tree.root.left.value != leftHash {
		t.Errorf("Left leaf hash mismatch: expected %s, got %s", leftHash, tree.root.left.value)
	}

	if tree.root.right.value != rightHash {
		t.Errorf("Right leaf hash mismatch: expected %s, got %s", rightHash, tree.root.right.value)
	}

	expectedRootHash := hash(leftHash + rightHash)
	if tree.root.value != expectedRootHash {
		t.Errorf("Root hash mismatch: expected %s, got %s", expectedRootHash, tree.root.value)
	}
}

func testEvenNumberOfElementsGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"a", "b", "c", "d"}
	tree.Build(data)

	if tree.root == nil {
		t.Fatal("Root should not be nil")
	}

	leafCount := countLeavesGeneric(tree.root)
	if leafCount != 4 {
		t.Errorf("Expected 4 leaves, got %d", leafCount)
	}

	if !containsAllDataGeneric(tree.root, data) {
		t.Error("Tree should contain all original data")
	}
}

func testOddNumberOfElementsGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"a", "b", "c"}
	tree.Build(data)

	if tree.root == nil {
		t.Fatal("Root should not be nil")
	}

	leafCount := countLeavesGeneric(tree.root)
	if leafCount != 4 {
		t.Errorf("Expected 4 leaves for odd number of elements, got %d", leafCount)
	}

	leaves := getLeavesGeneric(tree.root)
	lastLeafCount := 0
	for _, leaf := range leaves {
		if leaf.key == "c" {
			lastLeafCount++
		}
	}

	if lastLeafCount != 2 {
		t.Errorf("Expected 2 copies of last element 'c', got %d", lastLeafCount)
	}
}

func testHashConsistencyGeneric(t *testing.T) {
	data1 := []StringType{"test1", "test2", "test3"}
	data2 := []StringType{"test1", "test2", "test3"}

	tree1 := &MTree[StringType]{}
	tree2 := &MTree[StringType]{}

	tree1.Build(data1)
	tree2.Build(data2)

	if tree1.root.value != tree2.root.value {
		t.Error("Same data should produce same merkle root hash")
	}

	data3 := []StringType{"different", "data"}
	tree3 := &MTree[StringType]{}
	tree3.Build(data3)

	if tree1.root.value == tree3.root.value {
		t.Error("Different data should produce different merkle root hashes")
	}
}

func testTreeStructureGeneric(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"1", "2", "3", "4", "5"}
	tree.Build(data)

	if !isBalancedGeneric(tree.root) {
		t.Error("Merkle tree should be balanced")
	}

	if !hasValidNodeStructureGeneric(tree.root) {
		t.Error("All nodes should have either 0 or 2 children")
	}
}

func testVerifyIntegrity(t *testing.T) {
	tree := &MTree[StringType]{}
	data := []StringType{"block1", "block2", "block3"}
	tree.Build(data)

	if !tree.Verify() {
		t.Error("Tree should verify integrity correctly")
	}

	tree.root.value = "corrupted_hash"
	if tree.Verify() {
		t.Error("Tree with corrupted root hash should not verify")
	}
}

func countLeavesGeneric[T Hasher](node *Node[T]) int {
	if node == nil {
		return 0
	}
	if node.left == nil && node.right == nil {
		return 1
	}
	return countLeavesGeneric(node.left) + countLeavesGeneric(node.right)
}

func getLeavesGeneric[T Hasher](node *Node[T]) []*Node[T] {
	if node == nil {
		return nil
	}
	if node.left == nil && node.right == nil {
		return []*Node[T]{node}
	}
	return append(getLeavesGeneric(node.left), getLeavesGeneric(node.right)...)
}

func containsAllDataGeneric[T Hasher](node *Node[T], data []T) bool {
	leaves := getLeavesGeneric(node)

	dataMap := make(map[string]bool)
	for _, d := range data {
		dataMap[d.String()] = true
	}

	for _, leaf := range leaves {
		if !dataMap[leaf.key] {
			return false
		}
	}

	return true
}

func isBalancedGeneric[T Hasher](node *Node[T]) bool {
	if node == nil {
		return true
	}

	leftHeight := heightGeneric(node.left)
	rightHeight := heightGeneric(node.right)

	if abs(leftHeight-rightHeight) > 1 {
		return false
	}

	return isBalancedGeneric(node.left) && isBalancedGeneric(node.right)
}

func abs(val int) int {
	if val > 0 {
		return val
	}

	return -val
}

func heightGeneric[T Hasher](node *Node[T]) int {
	if node == nil {
		return 0
	}
	return 1 + max(heightGeneric(node.left), heightGeneric(node.right))
}

func hasValidNodeStructureGeneric[T Hasher](node *Node[T]) bool {
	if node == nil {
		return true
	}

	hasLeft := node.left != nil
	hasRight := node.right != nil

	if hasLeft != hasRight {
		return false
	}

	return hasValidNodeStructureGeneric(node.left) && hasValidNodeStructureGeneric(node.right)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func BenchmarkMerkleTreeBuildGeneric(b *testing.B) {
	data := make([]StringType, 1000)
	for i := range data {
		data[i] = StringType(fmt.Sprintf("data%d", i))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree := &MTree[StringType]{}
		tree.Build(data)
	}
}

func BenchmarkMerkleTreeVerify(b *testing.B) {
	data := make([]StringType, 1000)
	for i := range data {
		data[i] = StringType(fmt.Sprintf("data%d", i))
	}
	tree := &MTree[StringType]{}
	tree.Build(data)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tree.Verify()
	}
}

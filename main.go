package main

import "fmt"

type StringType string

func (s StringType) String() string {
	return string(s)
}

type IntType int

func (i IntType) String() string {
	return fmt.Sprintf("%d", i)
}

type CustomType struct {
	ID   int
	Name string
}

func (c CustomType) String() string {
	return fmt.Sprintf("%d:%s", c.ID, c.Name)
}

func main() {
	fmt.Println("=== String Tree ===")
	stringValues := []StringType{"block1", "block2", "block3"}
	stringTree := &MTree[StringType]{}
	stringTree.Build(stringValues)
	stringTree.Print()
	fmt.Printf("Root hash: %s\n", stringTree.GetRootHash())
	fmt.Printf("Integrity verified: %t\n\n", stringTree.Verify())

	fmt.Println("=== Int Tree ===")
	intValues := []IntType{1, 2, 3, 4, 5}
	intTree := &MTree[IntType]{}
	intTree.Build(intValues)
	intTree.Print()
	fmt.Printf("Integrity verified: %t\n\n", intTree.Verify())

	fmt.Println("=== Custom Type Tree ===")
	customValues := []CustomType{
		{1, "Alice"},
		{2, "Bob"},
		{3, "Charlie"},
	}
	customTree := &MTree[CustomType]{}
	customTree.Build(customValues)
	customTree.Print()
	fmt.Printf("Integrity verified: %t\n", customTree.Verify())
}

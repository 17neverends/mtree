# Merkle Tree Implementation in Go

A generic, type-safe implementation of Merkle Tree data structure in Go.

## Features

- **Generic implementation** - works with any type implementing `Hasher` interface
- **Type-safe** - compile-time type checking
- **Efficient** - minimal allocations with pre-sized arrays
- **Comprehensive testing** - full test coverage with benchmarks
- **Integrity verification** - built-in tree validation

## API

### MTree[T Hasher]

- **Build(data []T)** - Builds tree from data slice

- **Verify()** bool - Verifies tree integrity

- **GetRootHash()** string - Returns root hash

- **Print()** - Prints tree structure

## Usage
### Basic example

```go
package main

import "fmt"

func main() {
    // Create Merkle Tree with string data
    tree := &MTree[StringType]{}
    data := []StringType{"block1", "block2", "block3", "block4"}
    
    // Build the tree
    tree.Build(data)
    
    // Print tree structure
    tree.Print()
    
    // Verify integrity
    if tree.Verify() {
        fmt.Println("Tree integrity verified!")
    }
    
    // Get root hash
    rootHash := tree.GetRootHash()
    fmt.Printf("Root hash: %s\n", rootHash)
}
```

### CustomTypes

```go
type CustomData struct {
    ID   int
    Name string
}

func (c CustomData) String() string {
    return fmt.Sprintf("%d:%s", c.ID, c.Name)
}

func main() {
    tree := &MTree[CustomData]{}
    data := []CustomData{
        {1, "Alice"},
        {2, "Bob"}, 
        {3, "Charlie"},
    }
    
    tree.Build(data)
    tree.Print()
}
```

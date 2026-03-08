package main

import (
	"fmt"

	"assignment01bca_22I-1566/assignment01bca"
)

func main() {

	rollNo := "22I-1566"
	genesisNonce := 22

	bc := assignment01bca.NewBlockchain("Genesis Block - "+rollNo, genesisNonce)

	bc.AddBlock("Ali pays Sara 50 roll tail 566", 100)
	bc.AddBlock("Bob to Alice", 200)
	bc.AddBlock("Charlie to Daniyal", 300)

	bc.ListBlocks()

	fmt.Println("Initial verification:", bc.VerifyChain())

	fmt.Println("\nTampering Block 1...")
	bc.ChangeBlock(1, "Tampered transaction for Block 1")

	fmt.Println("\nVerification after tampering:", bc.VerifyChain())
}
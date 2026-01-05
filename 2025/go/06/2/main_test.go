package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Input() []byte {
	fptr := flag.String("input", "input.txt", "file path to read from")
	flag.Parse()

	contents, err := os.ReadFile(*fptr)
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func Example() []byte {
	fptr := flag.String("example", "example.txt", "file path to read from")
	flag.Parse()

	contents, err := os.ReadFile(*fptr)
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func TestExample(t *testing.T) {
	const expected = 3263827
	assert.Equal(t, expected, Puzzle(Parse(Example())))
}

func TestInput(t *testing.T) {
	const expected = 11052310600986
	ti := time.Now()
	defer func() {
		fmt.Println("time", time.Since(ti))
	}()
	assert.Equal(t, expected, Puzzle(Parse(Input())))
}

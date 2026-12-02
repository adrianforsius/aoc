package main

import (
	"flag"
	"log"
	"os"
	"testing"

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

func MyExample() []byte {
	fptr := flag.String("example", "example.txt", "file path to read from")
	flag.Parse()

	contents, err := os.ReadFile(*fptr)
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func MyExample1() []byte {
	contents, err := os.ReadFile("example1.txt")
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func MyExample2() []byte {
	contents, err := os.ReadFile("example2.txt")
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func MyExample3() []byte {
	contents, err := os.ReadFile("example3.txt")
	if err != nil {
		log.Fatal(err)
	}
	return contents
}

func TestExample(t *testing.T) {
	const expected = 32
	assert.Equal(t, expected, Puzzle(Parse(MyExample())))
}

func TestExample1(t *testing.T) {
	const expected = 33
	assert.Equal(t, expected, Puzzle(Parse(MyExample1())))
}

func TestExample2(t *testing.T) {
	const expected = 55
	assert.Equal(t, expected, Puzzle(Parse(MyExample2())))
}

func TestExample3(t *testing.T) {
	const expected = 103
	assert.Equal(t, expected, Puzzle(Parse(MyExample3())))
}

func TestInput(t *testing.T) {
	const expected = 6860
	assert.Equal(t, expected, Puzzle(Parse(Input())))
}

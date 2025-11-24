package main

import (
	"log"
	"math/rand"
)

func main() {

	var m []int

	for range 100 {

		in := rand.Intn(300000)
		if in == 0 {
			continue
		}

		log.Println(in)

		m = Insert(in, m)
	}

	log.Println("smallest:", m[0])

	log.Println("\nextracting")
	top, result := Extract(m)

	for result != nil {
		log.Println(top)

		top, result = Extract(result)
	}

}

func Insert(value int, current []int) (result []int) {
	current = append(current, value)

	if len(current) == 1 {
		return current
	}

	index := len(current) - 1

	return bubbleup(current, index)
}

func bubbleup(current []int, index int) []int {

	parent := (index - 1) / 2

	if current[parent] <= current[index] {
		return current
	}

	current[parent] ^= current[index]
	current[index] = current[parent] ^ current[index]
	current[parent] ^= current[index]

	return bubbleup(current, parent)
}

func Extract(current []int) (top int, result []int) {

	if len(current) == 0 {
		return 0, nil
	}

	if len(current) == 1 {
		return current[0], []int{}
	}

	top = current[0]

	current[0] = current[len(current)-1]

	current = current[:len(current)-1]

	return top, bubbledown(current, 0)
}

func bubbledown(current []int, index int) []int {

	leftChild := 2*index + 1
	rightChild := 2*index + 2

	// if the node has no children
	if len(current)-1 < leftChild {
		return current
	}

	leftVal := current[leftChild]
	if len(current)-1 >= rightChild {

		if (current[rightChild] < leftVal) && current[rightChild] < current[index] {

			current[rightChild] ^= current[index]
			current[index] = current[rightChild] ^ current[index]
			current[rightChild] ^= current[index]

			return bubbledown(current, rightChild)
		}
	}

	if leftVal < current[index] {
		current[leftChild] ^= current[index]
		current[index] = current[leftChild] ^ current[index]
		current[leftChild] ^= current[index]
		return bubbledown(current, leftChild)
	}

	return current
}

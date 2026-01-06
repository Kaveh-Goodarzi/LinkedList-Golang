package main

import "fmt"

func main() {
	list := &LinkedList{}
	list.AddLast(10)
	list.AddLast(20)
	list.AddFirst(30)
	list.AddLast(40)
	list.AddLast(50)

	fmt.Println(list.GetKthFromTheEnd(1))
}
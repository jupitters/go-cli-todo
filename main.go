package main

import "fmt"

func main() {
	todos := Todos{}
	todos.add("Estudar Go")
	todos.add("Ir no mercado")

	fmt.Printf("%v\n", todos)

	todos.delete(1)
	fmt.Printf("%+v", todos)
}

package main

func main() {
	todos := Todos{}
	todos.add("Estudar Go")
	todos.add("Ir no mercado")

	todos.toggle(1)
	todos.print()
}

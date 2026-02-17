package main

func main() {
	todos := Todos{}
	storage := NewStorage[Todos]("todos.json")
	storage.Load(&todos)
	todos.add("Estudar Go")
	todos.add("Ir no mercado")

	todos.toggle(0)
	todos.print()
	storage.Save(todos)
}

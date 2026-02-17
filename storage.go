package main

type Storage[T any] struct {
	FileName string
}

func NewStorage[t any](fileName string) *Storage[t] {
	return &Storage[t]{FileName: fileName}
}

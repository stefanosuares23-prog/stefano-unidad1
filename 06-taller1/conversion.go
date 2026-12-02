package main

import "fmt"

func main() {
	litros := 40
	km := 85400.5
	consumo := km / float64(litros)
	fmt.Println("Consumo: ", consumo, " marca")
}
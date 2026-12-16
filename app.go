package main

import "fmt"

func main() {
    var name string

    fmt.Print("Qual é seu nome: ")
    fmt.Scanln(&name)

    fmt.Printf("Oi, %s! Eu sou a linguagem Go!\n", name)
}

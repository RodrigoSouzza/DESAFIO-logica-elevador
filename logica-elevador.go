package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Elevador struct {
	Nome string
	Andar int
	Estado string
}

func main() {

	estados := []string{ "parado", "subindo", "descendo" }

	elevadorA := Elevador{ "A", rand.Intn(13), estados[rand.Intn(3)] }
	elevadorB := Elevador{ "B", rand.Intn(13), estados[rand.Intn(3)] }

	var andarDoUsuario int
	var direcaoDoElevador string

	fmt.Print("Qual andar você está? ")
	fmt.Scan(&andarDoUsuario)

	if andarDoUsuario < 0 || andarDoUsuario > 12 {
		fmt.Println("Esse andar não existe!")
		return
	}

	fmt.Print("Qual direção você deseja? ")
	fmt.Scan(&direcaoDoElevador)

	if(andarDoUsuario == 0 && direcaoDoElevador == "baixo") || (andarDoUsuario == 12 && direcaoDoElevador == "cima") {
		fmt.Println("Movimento impossível para o andar atual!")
		return
	}
	
	distanciaA := math.Abs(float64(elevadorA.Andar - andarDoUsuario))
	distanciaB := math.Abs(float64(elevadorB.Andar - andarDoUsuario))

	fmt.Printf("\n *===*===*===*===*===*===*===*===*===*===*===*===*===*===*===*===*")
	fmt.Printf("\n Elevador %s: andar %d, estado %s", elevadorA.Nome, elevadorA.Andar, elevadorA.Estado)
	fmt.Printf("\n Elevador %s: andar %d, estado %s", elevadorB.Nome, elevadorB.Andar, elevadorB.Estado)
	fmt.Printf("\n *===*===*===*===*===*===*===*===*===*===*===*===*===*===*===*===*")

	elevadorEscolhido := "A"
	motivoEscolha := "Está mais perto."

	if distanciaB < distanciaA {
		elevadorEscolhido = "B"
	}	
	
	fmt.Printf("\n Solicitação: andar %d, direção %s", andarDoUsuario, direcaoDoElevador)
	fmt.Printf("\n Elevador escolhido: %s (%s) \n ", elevadorEscolhido, motivoEscolha)
}
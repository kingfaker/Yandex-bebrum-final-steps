package main

import (
	"FinalQuets/Quest_4"
	"fmt"
	"strings"
)

func main() {
	tiger := Quest_4.NewAnimal("Барсик", "Тигр", 5, "Ррр")

	// Проверка GetInfo
	expectedInfo := "Имя: Барсик, Вид: Тигр, Возраст: 5"
	if info := tiger.GetInfo(); !strings.Contains(info, "Барсик") || !strings.Contains(info, "Тигр") {
		fmt.Printf("GetInfo() = %v, ожидается %v\n", info, expectedInfo)
	}

	// Проверка MakeSound
	if sound := tiger.MakeSound(); sound != "Ррр" {
		fmt.Printf("MakeSound() = %v, ожидается 'Ррр'\n", sound)
	}

	// Проверка Name()
	if name := tiger.GetName(); name != "Барсик" {
		fmt.Printf("GetName() = %v, ожидается 'Барсик'\n", name)
	}
}

package Quest_4

import (
	"fmt"
)

type Animal interface {
	MakeSound() string
	GetName() string
	GetInfo() string
}

type animal struct {
	name    (string)
	species (string)
	age     (int)
	sound   (string)
}

type ZooKeeper struct {
}

func (z ZooKeeper) Feed(animal Animal) {
	fmt.Printf("Смотритель зоопарка кормит %v. %v!", animal.GetName(), animal.MakeSound())
}

func NewAnimal(name, species string, age int, sound string) Animal {
	return animal{name: name, species: species, age: age, sound: sound}
}
func (s animal) MakeSound() string {
	return s.sound
}
func (s animal) GetName() string {
	return s.name
}
func (s animal) GetInfo() string {
	info := fmt.Sprintf("Имя: %v, Вид: %v, Возраст: %v", s.name, s.species, s.age)
	return info
}

func ZooShow(animals []Animal) {
	for _, animal := range animals {
		fmt.Println(animal.GetInfo())
		fmt.Println(animal.MakeSound())
	}
}

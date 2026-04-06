package Quest_1

import (
	"fmt"
)

func main() {
	var mesto1, mesto2, mesto3, mesto4, mesto5 string
	//var p1,p2,p3,p4,p5 bool
	var vvod string
	var poz, occ int

	for {
		vvod = ""
		poz = 0
		fmt.Scanln(&vvod, &poz)

		if vvod == "" {
			continue
		}

		switch vvod {
		case "очередь":
			if mesto1 == "" {
				fmt.Println("1. -")
			} else {
				fmt.Printf("1. %v\n", mesto1)
			}
			if mesto2 == "" {
				fmt.Println("2. -")
			} else {
				fmt.Printf("2. %v\n", mesto2)
			}
			if mesto3 == "" {
				fmt.Println("3. -")
			} else {
				fmt.Printf("3. %v\n", mesto3)
			}
			if mesto4 == "" {
				fmt.Println("4. -")
			} else {
				fmt.Printf("4. %v\n", mesto4)
			}
			if mesto5 == "" {
				fmt.Println("5. -")
			} else {
				fmt.Printf("5. %v\n", mesto5)
			}
			continue
		case "количество":
			zanyato := 0
			if mesto1 != "" {
				zanyato++
			}
			if mesto2 != "" {
				zanyato++
			}
			if mesto3 != "" {
				zanyato++
			}
			if mesto4 != "" {
				zanyato++
			}
			if mesto5 != "" {
				zanyato++
			}
			svobodno := 5 - zanyato
			fmt.Printf("Осталось свободных мест: %v\nВсего человек в очереди: %v\n", svobodno, zanyato)
			continue
		case "конец":
			if mesto1 == "" {
				fmt.Println("1. -")
			} else {
				fmt.Printf("1. %v\n", mesto1)
			}
			if mesto2 == "" {
				fmt.Println("2. -")
			} else {
				fmt.Printf("2. %v\n", mesto2)
			}
			if mesto3 == "" {
				fmt.Println("3. -")
			} else {
				fmt.Printf("3. %v\n", mesto3)
			}
			if mesto4 == "" {
				fmt.Println("4. -")
			} else {
				fmt.Printf("4. %v\n", mesto4)
			}
			if mesto5 == "" {
				fmt.Println("5. -")
			} else {
				fmt.Printf("5. %v\n", mesto5)
			}
			return

		}

		if poz > 5 || poz < 1 {
			fmt.Printf("Запись на место номер %v невозможна: некорректный ввод\n", poz)
		}
		switch poz {
		case 1:
			if mesto1 == "" {
				mesto1 = vvod
				occ++
			} else if occ == 5 {
				fmt.Println("Запись на место номер 1 невозможна: очередь переполнена")
			} else {
				fmt.Println("Запись на место номер 1 невозможна: место уже занято")
			}
		case 2:
			if mesto2 == "" {
				mesto2 = vvod
				occ++
			} else if occ == 5 {
				fmt.Println("Запись на место номер 2 невозможна: очередь переполнена")
			} else {
				fmt.Println("Запись на место номер 2 невозможна: место уже занято")
			}
		case 3:
			if mesto3 == "" {
				mesto3 = vvod
				occ++
			} else if occ == 5 {
				fmt.Println("Запись на место номер 3 невозможна: очередь переполнена")
			} else {
				fmt.Println("Запись на место номер 3 невозможна: место уже занято")
			}
		case 4:
			if mesto4 == "" {
				mesto4 = vvod
				occ++
			} else if occ == 5 {
				fmt.Println("Запись на место номер 4 невозможна: очередь переполнена")
			} else {
				fmt.Println("Запись на место номер 4 невозможна: место уже занято")
			}
		case 5:
			if mesto5 == "" {
				mesto5 = vvod
				occ++
			} else if occ == 5 {
				fmt.Println("Запись на место номер 5 невозможна: очередь переполнена")
			} else {
				fmt.Println("Запись на место номер 5 невозможна: место уже занято")
			}
		}
	}
}

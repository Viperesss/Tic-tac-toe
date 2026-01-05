package main

import "fmt"

func main() {

	const N = 3
	step := false

	//Создание и заполнение поля
	var board [N][N]string
	for j := 0; j < N; j++ {
		for k := 0; k < N; k++ {
			board[j][k] = " "
		}
	}

	var row, column int

	//Игровой цикл
	for {
		draw := 0
		//Ход крество
		if step == false {
			fmt.Printf("\nХод крестов\n\n")
			fmt.Printf("   0   1   2 \n0  %v | %v | %v \n  -----------\n1  %v | %v | %v \n  -----------\n2  %v | %v | %v \n\n", board[0][0], board[0][1], board[0][2], board[1][0], board[1][1], board[1][2], board[2][0], board[2][1], board[2][2])
			for {
				fmt.Print("Введите координаты хода: ")
				fmt.Scan(&row, &column)
				if row < 0 || column < 0 || row >= N || column >= N {
					fmt.Println("Выход за границы поля")
					continue
				}
				if board[row][column] != " " {
					fmt.Println("Клетка занята")
					continue
				}
				board[row][column] = "X"
				break
			}
			//Ход нулей
		} else {
			fmt.Printf("\nХод нулей\n\n")
			fmt.Printf("   0   1   2 \n0  %v | %v | %v \n  -----------\n1  %v | %v | %v \n  -----------\n2  %v | %v | %v \n\n", board[0][0], board[0][1], board[0][2], board[1][0], board[1][1], board[1][2], board[2][0], board[2][1], board[2][2])
			for {
				fmt.Print("Введите координаты хода: ")
				fmt.Scan(&row, &column)
				if row < 0 || column < 0 || row >= N || column >= N {
					fmt.Println("Выход за границы поля")
					continue
				}
				if board[row][column] != " " {
					fmt.Println("Клетка занята")
					continue
				}
				board[row][column] = "O"
				break
			}
		}

		//Проверка победы
		victoryX := false
		victoryO := false

		//Проверка строк
		var rowsO, rowsX = 0, 0
		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				if board[i][j] == "O" {
					rowsO++
				} else if board[i][j] == "X" {
					rowsX++
				}
				if rowsO == N {
					victoryO = true
				} else if rowsX == N {
					victoryX = true
				}
			}
			rowsO = 0
			rowsX = 0
		}

		//Проверка столбцов
		var columnsO, columnsX = 0, 0
		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				if board[j][i] == "O" {
					columnsO++
				} else if board[j][i] == "X" {
					columnsX++
				}
				if columnsO == N {
					victoryO = true
				} else if columnsX == N {
					victoryX = true
				}
			}
			columnsO = 0
			columnsX = 0
		}

		//Проверка главной диагонали
		var maindiagonalO, maindiagonalX = 0, 0
		for i := 0; i < N; i++ {
			if board[i][i] == "O" {
				maindiagonalO++
			} else if board[i][i] == "X" {
				maindiagonalX++
			}

		}
		if maindiagonalO == N {
			victoryO = true
		} else if maindiagonalX == N {
			victoryX = true
		}

		//Проверка побочной диагонали
		dopdiagonalO, dopdiagonalX := 0, 0
		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				if i+j == N-1 && board[i][j] == "O" {
					dopdiagonalO++
				} else if i+j == N-1 && board[i][j] == "X" {
					dopdiagonalX++
				}
			}
		}
		if dopdiagonalO == N {
			victoryO = true
		} else if dopdiagonalX == N {
			victoryX = true
		}

		//Победа и выход из игры
		if victoryO == true {
			fmt.Println("Победа нулей")
			break
		} else if victoryX == true {
			fmt.Println("Победа крестов")
			break
		}

		//Смена хода
		step = !step

		//счётчик пустых клеток
		for i := 0; i < N; i++ {
			for j := 0; j < N; j++ {
				if board[i][j] == " " {
					draw++
				}
			}
		}

		//выход из игры в случае ничьи
		if draw == 0 {
			fmt.Println("Ничья!")
			break
		}
	}

}

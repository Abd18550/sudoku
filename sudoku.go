package main

import "fmt"

// Define the Sudoku board
var board = [][]int{
	{0, 9, 6, 0, 4, 0, 0, 0, 1},
	{1, 0, 0, 0, 6, 0, 0, 0, 4},
	{5, 0, 4, 8, 1, 0, 3, 9, 0},
	{0, 0, 7, 9, 5, 0, 0, 4, 3},
	{0, 3, 0, 0, 8, 0, 0, 0, 0},
	{4, 0, 5, 0, 2, 3, 0, 1, 8},
	{0, 1, 0, 6, 3, 0, 0, 5, 9},
	{0, 5, 9, 0, 7, 0, 8, 3, 0},
	{0, 0, 3, 5, 9, 0, 0, 0, 7},
}

func print() {
	for _, rows := range board {
		fmt.Println(rows)
	}
}

// Function to solve the Sudoku puzzle
func solveSudoku(board [][]int) bool {
	emptyCell := findEmptyCell(board)
	if emptyCell == nil {
		// No empty cells left, puzzle is solved
		return true
	}

	row, col := emptyCell[0], emptyCell[1]

	for num := 1; num <= 9; num++ {
		if isValidMove(board, row, col, num) {
			board[row][col] = num

			if solveSudoku(board) {
				return true
			}

			// Undo the move if it leads to an incorrect solution
			board[row][col] = 0
		}
	}

	// Backtrack as no valid number was found
	return false
}

// Function to find the next empty cell in the board
func findEmptyCell(board [][]int) []int {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if board[i][j] == 0 {
				return []int{i, j}
			}
		}
	}
	return nil
}

// Function to check if a move is valid
func isValidMove(board [][]int, row, col, num int) bool {
	// Check if the number exists in the same row
	for i := 0; i < 9; i++ {
		if board[row][i] == num {
			return false
		}
	}
	// Check if the number exists in the same column
	for i := 0; i < 9; i++ {
		if board[i][col] == num {
			return false
		}
	}

	// Check if the number exists in the same 3x3 grid
	startRow := (row / 3) * 3
	startCol := (col / 3) * 3
	for i := startRow; i < startRow+3; i++ {
		for j := startCol; j < startCol+3; j++ {
			if board[i][j] == num {
				return false
			}
		}
	}

	return true
}

func main() {
	if len(board) != 9 || len(board[0]) != 9 || len(board[1]) != 9 || len(board[2]) != 9 || len(board[3]) != 9 || len(board[4]) != 9 || len(board[5]) != 9 || len(board[6]) != 9 || len(board[7]) != 9 || len(board[8]) != 9 {
		fmt.Println("Error")
		return
	}
	print()
	fmt.Println()
	if solveSudoku(board) {
		print()
	} else {
		fmt.Println("Error")
	}
}

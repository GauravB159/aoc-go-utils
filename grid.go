package aocutils

import (
	"fmt"
	"strconv"
)

type Grid struct {
	Data map[Key]int
	Rows int
	Cols int
}

type Key struct {
	Row int
	Col int
}

func CreateGrid(lines []string) Grid {
	grid := Grid{
		Data: make(map[Key]int, len(lines)*len(lines[0])),
		Rows: len(lines),
		Cols: len(lines[0]),
	}
	for row, line := range lines {
		for col, char := range line {
			value, _ := strconv.Atoi(string(char))
			grid.Data[Key{Row: row, Col: col}] = value
		}
	}
	return grid
}

func CreateGridByDimensions(width int, height int, fill int) Grid {
	grid := Grid{
		Data: make(map[Key]int, width*height),
		Rows: height,
		Cols: width,
	}
	for i := 0; i < width; i++ {
		for j := 0; j < height; j++ {
			grid.SetValue(j, i, fill)
		}
	}
	return grid
}

func CreateCharacterGrid(lines []string) Grid {
	grid := Grid{
		Data: make(map[Key]int, len(lines)*len(lines[0])),
		Rows: len(lines),
		Cols: len(lines[0]),
	}
	for row, line := range lines {
		for col, char := range line {
			value := int(char)
			grid.Data[Key{Row: row, Col: col}] = value
		}
	}
	return grid
}

func (key *Key) PrevCol() Key {
	return Key{
		Row: key.Row,
		Col: key.Col - 1,
	}
}

func (key *Key) NextCol() Key {
	return Key{
		Row: key.Row,
		Col: key.Col + 1,
	}
}

func (key *Key) PrevRow() Key {
	return Key{
		Row: key.Row - 1,
		Col: key.Col,
	}
}

func (key *Key) NextRow() Key {
	return Key{
		Row: key.Row + 1,
		Col: key.Col,
	}
}

func (grid *Grid) GetNumRows() int {
	return grid.Rows
}

func (grid *Grid) GetNumCols() int {
	return grid.Cols
}

func (grid *Grid) GetData() map[Key]int {
	return grid.Data
}

func (grid *Grid) GetValue(row int, col int) (int, bool) {
	key := Key{Row: row, Col: col}
	value, exists := grid.Data[key]
	return value, exists
}

func (grid *Grid) GetPrevCol(key *Key) (int, bool) {
	new_key := key.PrevCol()
	return grid.GetValue(new_key.Row, new_key.Col)
}

func (grid *Grid) GetNextCol(key *Key) (int, bool) {
	new_key := key.NextCol()
	return grid.GetValue(new_key.Row, new_key.Col)
}

func (grid *Grid) GetPrevRow(key *Key) (int, bool) {
	new_key := key.PrevRow()
	return grid.GetValue(new_key.Row, new_key.Col)
}

func (grid *Grid) GetNextRow(key *Key) (int, bool) {
	new_key := key.NextRow()
	return grid.GetValue(new_key.Row, new_key.Col)
}

func (grid *Grid) SetValue(row int, col int, value int) {
	key := Key{Row: row, Col: col}
	grid.Data[key] = value
}

func (grid *Grid) Exists(row int, col int) bool {
	key := Key{Row: row, Col: col}
	_, exists := grid.Data[key]
	return exists
}

func (grid *Grid) Copy() Grid {
	dataCopy := make(map[Key]int)
	for key := range grid.Data {
		dataCopy[key] = grid.Data[key]
	}
	return Grid{Rows: grid.Rows, Cols: grid.Cols, Data: dataCopy}
}

func (grid *Grid) Print() {
	for i := 0; i < grid.Rows; i++ {
		for j := 0; j < grid.Cols; j++ {
			data, _ := grid.GetValue(i, j)
			fmt.Printf("%d", data)
		}
		fmt.Println()
	}
	fmt.Println()
}

func (grid *Grid) PrintChar() {
	for i := 0; i < grid.Rows; i++ {
		for j := 0; j < grid.Cols; j++ {
			data, _ := grid.GetValue(i, j)
			fmt.Printf("%s", string(rune(data)))
		}
		fmt.Println()
	}
	fmt.Println()
}

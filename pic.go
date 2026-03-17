package main


func Pic(dx, dy int) [][]uint8 {
	res := make([][]uint8, dy)
	for i := range res {
		res[i] = make([]uint8, dx)
		for j := range res[i] {
			res[i][j] = uint8(2 * i * j)
		}
	}
	
	return res
}

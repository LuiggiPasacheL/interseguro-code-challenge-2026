package models

type Matrix [][]float64

func (m Matrix) GetM() int {
	return len(m)
}

func (m Matrix) GetN() int {
	if m == nil {
		return 0
	}

	return len(m[0])
}

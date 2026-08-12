package service

import (
	"go-refactorizacion-qr/internal/models"
	"math"
)

func QRRefactoring(matrix models.Matrix) (Q models.Matrix, R models.Matrix, err error) {
	m := matrix.GetM()
	n := matrix.GetN()

	Q = make([][]float64, m)
	for i := range Q {
		Q[i] = make([]float64, n)
	}

	R = make([][]float64, n)
	for i := range R {
		R[i] = make([]float64, n)
	}

	// Gram-Schmidt algorithm
	for j := 0; j < n; j++ {
		// Copy column j of A
		v := make([]float64, m)
		for i := 0; i < m; i++ {
			v[i] = matrix[i][j]
		}

		// Orthogonalization
		for k := 0; k < j; k++ {
			R[k][j] = 0
			for i := 0; i < m; i++ {
				R[k][j] += Q[i][k] * matrix[i][j]
			}
			for i := 0; i < m; i++ {
				v[i] -= R[k][j] * Q[i][k]
			}
		}

		// Normalization
		norm := 0.0
		for i := 0; i < m; i++ {
			norm += v[i] * v[i]
		}
		norm = math.Sqrt(norm)

		if norm < 1e-10 {
			return nil, nil, ErrLinearIndepentent
		}

		R[j][j] = norm
		for i := 0; i < m; i++ {
			Q[i][j] = v[i] / norm
		}
	}

	return Q, R, nil
}

func RotateMatrix(matrix models.Matrix) (rotated models.Matrix, err error) {

	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return nil, ErrEmptyMatrix
	}

	m := len(matrix)
	n := len(matrix[0])

	rotated = make([][]float64, n)
	for i := range rotated {
		rotated[i] = make([]float64, m)
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			rotated[j][m-1-i] = matrix[i][j]
		}
	}

	return rotated, nil
}

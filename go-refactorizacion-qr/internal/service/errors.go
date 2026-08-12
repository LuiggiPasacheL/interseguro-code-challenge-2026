package service

import "errors"

var ErrLinearIndepentent = errors.New("Matrix columns are linearly dependent")
var ErrEmptyMatrix = errors.New("Empty Matrix")

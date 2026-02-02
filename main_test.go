package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		wantLen int
		wantNil bool
	}{
		{
			name:    "correct input",
			input:   100,
			wantLen: 100,
			wantNil: false,
		},
		{
			name:    "0 elements",
			input:   0,
			wantLen: 0,
			wantNil: true,
		},
		{
			name:    "negative elements",
			input:   -1,
			wantLen: 0,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.input)
			assert.Len(t, result, tt.wantLen)
			if tt.wantNil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name    string
		input   []int
		wantRes int
	}{
		{
			name:    "correct input",
			input:   []int{0, 1, 2, 3, 4, 5},
			wantRes: 5,
		},
		{
			name:    "nil input",
			input:   nil,
			wantRes: 0,
		},
		{
			name:    "0 elemets",
			input:   []int{},
			wantRes: 0,
		},
		{
			name:    "1 elemet",
			input:   []int{100},
			wantRes: 100,
		},
	}
	var result int
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result = maximum(tt.input)
			assert.Equal(t, tt.wantRes, result)
		})
	}
}

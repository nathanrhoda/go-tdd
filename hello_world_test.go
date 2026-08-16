package hello_world_test

import (
	helloworld "go-tdd"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHelloWorld(t *testing.T) {
	name := "Nathan"
	greeting := helloworld.SayHello(name)

	assert.Equal(t, "Hello Nathan", greeting)
}

func TestSayHello(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "regular name", input: "Nathan", expected: "Hello Nathan"},
		{name: "empty name", input: "", expected: "Hello "},
		{name: "name with spaces", input: "John Doe", expected: "Hello John Doe"},
		{name: "unicode name", input: "Renée", expected: "Hello Renée"},
		{name: "special characters", input: "O'Brien-Smith", expected: "Hello O'Brien-Smith"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, helloworld.SayHello(tt.input))
		})
	}
}

package pkiutil

import (
	"testing"
	"time"
)

func Test_parseDuration(t *testing.T) {

	tests := []struct {
		name  string
		input string
		want  time.Duration
	}{
		{
			"correct test",
			"87600h",
			87600 * time.Hour,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseDuration(tt.input); got != tt.want {
				t.Errorf("parseDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

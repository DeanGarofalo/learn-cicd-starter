package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	goodHeader := http.Header{}
	goodHeader.Set("Authorization", "ApiKey abcdefghijklmnopqqrstuvwxyz123")
	badHeader := http.Header{}
	badHeader.Set("Authorization", "apikey abcdefghijkl")

	tests := []struct {
		name       string
		header     http.Header
		wantApikey string
		wantErr    bool
	}{
		{
			name:       "Good header",
			header:     goodHeader,
			wantApikey: "abcdefghijklmnopqqrstuvwxyz123",
			wantErr:    false,
		},
		{
			name:       "Bad header",
			header:     badHeader,
			wantApikey: "",
			wantErr:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := GetAPIKey(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetAPIKey() error = %v, wantErr %v,", err, tt.wantErr)
				return
			}
			if key != tt.wantApikey {
				t.Errorf("GetAPIKey() token= %v, wantApikey %v,", key, tt.wantApikey)
			}
		})
	}

}

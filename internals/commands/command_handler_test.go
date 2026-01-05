package commands

import (
	"errors"
	"testing"
)

func TestFormatWhatsappPhoneNumber(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{
			name:    "already formatted digits",
			input:   "1234567890",
			want:    "1234567890@s.whatsapp.net",
			wantErr: nil,
		},
		{
			name:    "strip symbols and spaces",
			input:   "+54 9-11 1234-5678",
			want:    "5491112345678@s.whatsapp.net",
			wantErr: nil,
		},
		{
			name:    "not enough digits",
			input:   "1234",
			want:    "",
			wantErr: ErrInvalidPhoneNumberArgument,
		},
		{
			name:    "no digits available",
			input:   "abc++--",
			want:    "",
			wantErr: ErrInvalidPhoneNumberArgument,
		},
		{
			name:    "mixed alphanumerics but valid",
			input:   "+12abc34-56",
			want:    "123456@s.whatsapp.net",
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FormatWhatsappPhoneNumber(tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

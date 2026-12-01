package privacy

import "testing"

func TestRedactor(t *testing.T) {
	r := NewRedactor(true, true, []string{"password", "pin", "cvv", "kode verifikasi"}, 50)

	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "credit card",
			in:   "Nomor kartu saya 4111-2222-3333-4444 ya",
			want: "Nomor kartu saya [REDACTED-CARD] ya",
		},
		{
			name: "OTP",
			in:   "Jangan bagikan OTP kamu: 123456",
			want: "Jangan bagikan [REDACTED-OTP]",
		},
		{
			name: "kode verifikasi",
			in:   "Kode verifikasi anda adalah 9876",
			want: "[REDACTED-OTP]",
		},
		{
			name: "password keyword",
			in:   "login pakai password: Rahasia123",
			want: "login pakai [REDACTED-SENSITIVE]",
		},
		{
			name: "URL token",
			in:   "buka https://example.com/cb?token=secret123&ok=1",
			want: "buka https://example.com/cb?token=[REDACTED]&ok=1",
		},
		{
			name: "normal text unchanged",
			in:   "Alamat kantor di Jl. Jenderal Sudirman No. 12",
			want: "Alamat kantor di Jl. Jenderal Sudirman No. 12",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := r.Redact(tc.in); got != tc.want {
				t.Fatalf("Redact(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("hello", 10); got != "hello" {
		t.Fatalf("Truncate short = %q", got)
	}
	if got := Truncate("halo dunia", 4); got != "halo…" {
		t.Fatalf("Truncate long = %q, want %q", got, "halo…")
	}
}

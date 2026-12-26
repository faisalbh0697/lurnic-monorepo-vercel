package utils

import "testing"

func TestStudentRequestLooksLikeApp(t *testing.T) {
	cases := []struct {
		name       string
		deviceName string
		ua         string
		want       bool
	}{
		{"app device name", "Minar Academy on Samsung SM-S918B", "axios/1.7.9", true},
		{"okhttp", "Samsung", "okhttp/4.12.0", true},
		{"cfnetwork", "", "MinarAcademy/1.0 CFNetwork/1496.0.7 Darwin/23.5.0", true},
		{"mobile chrome", "Chrome on Android", "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/130.0 Mobile Safari/537.36", false},
		{"desktop chrome", "Chrome on Windows", "Mozilla/5.0 Chrome/130.0", false},
		{"nextauth server axios", "Chrome on Windows", "axios/1.7.9", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StudentRequestLooksLikeApp(tc.deviceName, tc.ua)
			if got != tc.want {
				t.Fatalf("StudentRequestLooksLikeApp() = %v, want %v", got, tc.want)
			}
		})
	}
}

package ui

import (
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// wifiSpecialChars are chars that must be backslash-escaped per the WiFi QR spec.
const wifiSpecialChars = `\;,:"` + "`"

// escapeWiFi backslash-escapes special characters in a WiFi QR field value.
func escapeWiFi(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\;,:"`, r) {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// WiFiQRString returns the WiFi auth URI for embedding in a QR code.
// Format: WIFI:T:WPA;S:<ssid>;P:<pass>;;
// Special chars (\  ;  ,  :  ") are backslash-escaped per the WiFi QR spec.
func WiFiQRString(ssid, pass string) string {
	return "WIFI:T:WPA;S:" + escapeWiFi(ssid) + ";P:" + escapeWiFi(pass) + ";;"
}

// WiFiQRTerm generates a QR code for the WiFi credentials and renders it as a
// multi-line terminal string using half-block Unicode characters.
func WiFiQRTerm(ssid, pass string) (string, error) {
	q, err := qrcode.New(WiFiQRString(ssid, pass), qrcode.Low)
	if err != nil {
		return "", err
	}
	return q.ToSmallString(false), nil
}

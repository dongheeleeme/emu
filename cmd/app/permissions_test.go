package app

import "testing"

func TestExpandPermission(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Shorthands
		{"camera", "android.permission.CAMERA"},
		{"location", "android.permission.ACCESS_FINE_LOCATION"},
		{"coarse-location", "android.permission.ACCESS_COARSE_LOCATION"},
		{"microphone", "android.permission.RECORD_AUDIO"},
		{"storage", "android.permission.READ_EXTERNAL_STORAGE"},
		{"write-storage", "android.permission.WRITE_EXTERNAL_STORAGE"},
		{"contacts", "android.permission.READ_CONTACTS"},
		{"write-contacts", "android.permission.WRITE_CONTACTS"},
		{"phone", "android.permission.READ_PHONE_STATE"},
		{"call-phone", "android.permission.CALL_PHONE"},
		{"sms", "android.permission.READ_SMS"},
		{"send-sms", "android.permission.SEND_SMS"},
		{"calendar", "android.permission.READ_CALENDAR"},
		{"write-calendar", "android.permission.WRITE_CALENDAR"},
		{"sensors", "android.permission.BODY_SENSORS"},
		{"notifications", "android.permission.POST_NOTIFICATIONS"},
		{"bluetooth", "android.permission.BLUETOOTH_CONNECT"},
		{"nearby-devices", "android.permission.NEARBY_WIFI_DEVICES"},
		{"media-images", "android.permission.READ_MEDIA_IMAGES"},
		{"media-video", "android.permission.READ_MEDIA_VIDEO"},
		{"media-audio", "android.permission.READ_MEDIA_AUDIO"},

		// Case insensitive
		{"CAMERA", "android.permission.CAMERA"},
		{"Camera", "android.permission.CAMERA"},

		// Fully qualified passthrough
		{"android.permission.CAMERA", "android.permission.CAMERA"},
		{"com.example.CUSTOM_PERMISSION", "com.example.CUSTOM_PERMISSION"},

		// Unknown shorthand — uppercased with prefix
		{"internet", "android.permission.INTERNET"},
		{"wake_lock", "android.permission.WAKE_LOCK"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ExpandPermission(tt.input)
			if got != tt.want {
				t.Errorf("ExpandPermission(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

package cmd

import (
	"strings"
	"testing"
)

func TestLogcatRegex(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		match     bool
		timestamp string
		level     string
		tag       string
		message   string
	}{
		{
			"standard logcat line",
			"03-09 14:23:45.678  1234  5678 I MyTag   : Hello world",
			true, "03-09 14:23:45.678", "I", "MyTag", "Hello world",
		},
		{
			"tag with dots",
			"03-09 14:23:45.678  1234  5678 D com.example.MyClass: some message",
			true, "03-09 14:23:45.678", "D", "com.example.MyClass", "some message",
		},
		{
			"not a logcat line",
			"not a logcat line",
			false, "", "", "", "",
		},
		{
			"empty string",
			"",
			false, "", "", "", "",
		},
		{
			"logcat separator",
			"--------- beginning of system",
			false, "", "", "", "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := logcatRe.FindStringSubmatch(tt.line)
			if tt.match {
				if m == nil {
					t.Fatal("expected match, got nil")
				}
				if m[1] != tt.timestamp {
					t.Errorf("timestamp: got %q, want %q", m[1], tt.timestamp)
				}
				if m[2] != tt.level {
					t.Errorf("level: got %q, want %q", m[2], tt.level)
				}
				if strings.TrimSpace(m[3]) != tt.tag {
					t.Errorf("tag: got %q, want %q", strings.TrimSpace(m[3]), tt.tag)
				}
				if m[4] != tt.message {
					t.Errorf("message: got %q, want %q", m[4], tt.message)
				}
			} else if m != nil {
				t.Error("expected no match, got match")
			}
		})
	}

	// All levels should match
	t.Run("all log levels", func(t *testing.T) {
		for _, level := range []string{"V", "D", "I", "W", "E", "F"} {
			line := "03-09 14:23:45.678  1234  5678 " + level + " Tag     : message"
			if logcatRe.FindStringSubmatch(line) == nil {
				t.Errorf("level %s should match", level)
			}
		}
	})
}

func TestBuildFilterArgs(t *testing.T) {
	tests := []struct {
		name  string
		level string
		tag   string
		want  []string
	}{
		{"no filters", "", "", nil},
		{"level only", "W", "", []string{"*:W"}},
		{"tag only", "", "MyTag", []string{"MyTag:*", "*:S"}},
		{"both", "E", "CrashHandler", []string{"CrashHandler:E", "*:S"}},
		{"lowercase level", "w", "", []string{"*:W"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildFilterArgs(tt.level, tt.tag)
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("arg[%d]: got %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestFormatLogLine(t *testing.T) {
	t.Run("valid logcat line returns level", func(t *testing.T) {
		line := "03-09 14:23:45.678  1234  5678 W MyTag   : warning msg"
		_, level := formatLogLine(line, "D")
		if level != "W" {
			t.Errorf("expected level W, got %s", level)
		}
	})

	t.Run("non-logcat line preserves last level", func(t *testing.T) {
		_, level := formatLogLine("  at com.example.Foo.bar(Foo.java:42)", "E")
		if level != "E" {
			t.Errorf("expected level E (preserved), got %s", level)
		}
	})

	t.Run("output is non-empty", func(t *testing.T) {
		output, _ := formatLogLine("03-09 14:23:45.678  1234  5678 I Tag: msg", "D")
		if output == "" {
			t.Error("expected non-empty output")
		}
	})
}

func TestValidLevels(t *testing.T) {
	if len(validLevels) != 6 {
		t.Errorf("expected 6 valid levels, got %d", len(validLevels))
	}
	expected := map[string]bool{"V": true, "D": true, "I": true, "W": true, "E": true, "F": true}
	for _, l := range validLevels {
		if !expected[l] {
			t.Errorf("unexpected level %q", l)
		}
	}
}

func TestRedactSecrets(t *testing.T) {
	tests := []struct{ in, want string }{
		{"OkHttp Authorization: Bearer eyJabc.def.ghi", "OkHttp Authorization: Bearer ***"},
		{"authorization: basic dXNlcjpwYXNz", "authorization: basic ***"},
		{`{"access_token":"abc123","x":1}`, `{"access_token":"***","x":1}`},
		{"GET /x?api_key=SECRET&b=1", "GET /x?api_key=***&b=1"},
		{"password=hunter2", "password=***"},
		{"x-session=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2ln end", "x-session=*** end"},
		{"nothing sensitive here", "nothing sensitive here"},
	}
	for _, tt := range tests {
		if got := redactSecrets(tt.in); got != tt.want {
			t.Errorf("redactSecrets(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

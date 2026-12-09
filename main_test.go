package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNTHash(t *testing.T) {
	for input, want := range map[string]string{
		"":         "31d6cfe0d16ae931b73c59d7e0c089c0",
		"password": "8846f7eaee8fb117ad06bdd830b7586c",
		"Password": "a4f49c406510bdcab6824ee7c30fd852",
	} {
		got, err := ntHash([]byte(input))
		if err != nil || got != want {
			t.Fatalf("hash(%q) = %s, %v; want %s", input, got, err, want)
		}
	}
	if _, err := ntHash([]byte{0xff}); err == nil {
		t.Fatal("invalid UTF-8 accepted")
	}
}

func TestCLI(t *testing.T) {
	tests := []struct {
		args        []string
		input, want string
		fail        bool
	}{
		{[]string{"base64", "encode", "Привет"}, "", "0J/RgNC40LLQtdGC\n", false},
		{[]string{"base64", "decode", "aGVsbG8="}, "", "hello", false},
		{[]string{"base64", "encode"}, "hello\n", "aGVsbG8K\n", false},
		{[]string{"base64", "decode", "AAH/"}, "", string([]byte{0, 1, 255}), false},
		{[]string{"base64", "decode", "!!!!"}, "", "", true},
		{[]string{"ntlm", "decode", "abc"}, "", "", true},
		{[]string{"ntlm", "hash", ""}, "", "31d6cfe0d16ae931b73c59d7e0c089c0\n", false},
		{[]string{"ntlm"}, "password", "8846f7eaee8fb117ad06bdd830b7586c\n", false},
		{[]string{}, "", "", true},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args, "/"), func(t *testing.T) {
			var out bytes.Buffer
			err := run(tt.args, strings.NewReader(tt.input), &out)
			if (err != nil) != tt.fail || out.String() != tt.want {
				t.Fatalf("output=%q err=%v; want=%q fail=%v", out.String(), err, tt.want, tt.fail)
			}
		})
	}
}

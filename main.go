package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/crypto/md4"
)

const usage = `Использование:
  cnv base64 encode [текст]
  cnv base64 decode [base64]
  cnv ntlm
  cnv ntlm hash [текст]
Если аргумент отсутствует, данные читаются из stdin без удаления пробелов и перевода строки.
NTLM — односторонний NT-хеш (MD4 от UTF-16LE), декодирование невозможно.
Не используйте NTLM для хранения новых паролей. Секреты лучше передавать через stdin.
`

func ntHash(data []byte) (string, error) {
	if !utf8.Valid(data) {
		return "", errors.New("для NTLM требуется корректный UTF-8")
	}
	units := utf16.Encode([]rune(string(data)))
	encoded := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(encoded[i*2:], unit)
	}
	h := md4.New()
	_, _ = h.Write(encoded)
	return hex.EncodeToString(h.Sum(nil)), nil
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, err := io.WriteString(out, usage)
		return err
	}
	if len(args) == 1 && args[0] == "ntlm" {
		args = []string{"ntlm", "hash"}
	}
	if len(args) < 2 || len(args) > 3 {
		return errors.New(usage)
	}
	mode, action := args[0], args[1]
	if mode != "base64" && mode != "ntlm" {
		return fmt.Errorf("неизвестный формат: %s", mode)
	}
	if mode == "ntlm" && action != "hash" {
		return errors.New("NTLM поддерживает только hash: обратного декодирования нет")
	}
	if mode == "base64" && action != "encode" && action != "decode" {
		return errors.New("Base64 поддерживает encode и decode")
	}
	var data []byte
	var err error
	if len(args) == 3 {
		data = []byte(args[2])
	} else {
		data, err = io.ReadAll(in)
		if err != nil {
			return fmt.Errorf("чтение stdin: %w", err)
		}
	}
	switch mode {
	case "base64":
		if action == "encode" {
			_, err = fmt.Fprintln(out, base64.StdEncoding.EncodeToString(data))
		} else {
			var decoded []byte
			decoded, err = base64.StdEncoding.Strict().DecodeString(string(data))
			if err != nil {
				return fmt.Errorf("некорректный Base64: %w", err)
			}
			_, err = out.Write(decoded)
		}
	case "ntlm":
		var hash string
		hash, err = ntHash(data)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, hash)
	}
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, strings.TrimSpace(err.Error()))
		os.Exit(1)
	}
}

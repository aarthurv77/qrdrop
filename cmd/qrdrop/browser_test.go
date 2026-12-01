package main

import (
	"bytes"
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func TestQRPage(t *testing.T) {
	url := "http://192.168.0.12:8080/?t=abc&x=1"
	page, err := qrPage(url)
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)

	// A imagem embutida tem que ser um PNG de verdade.
	m := regexp.MustCompile(`data:image/png;base64,([A-Za-z0-9+/=]+)`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("a página não tem o PNG embutido")
	}
	png, err := base64.StdEncoding.DecodeString(m[1])
	if err != nil {
		t.Fatalf("base64 inválido: %v", err)
	}
	if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
		t.Error("o conteúdo embutido não começa com a assinatura de PNG")
	}

	// A URL aparece em texto, com o & escapado para não quebrar o HTML.
	if !strings.Contains(html, "?t=abc&amp;x=1") {
		t.Error("a URL não aparece escapada na página")
	}
	if strings.Contains(html, "?t=abc&x=1") {
		t.Error("a URL apareceu sem escapar o &")
	}
}

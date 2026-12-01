package main

// -browser: abre o QR grande no navegador do PC. Num projetor, o QR desenhado
// no terminal fica pequeno e difícil de escanear.

import (
	"encoding/base64"
	"fmt"
	"html"
	"os"
	"os/exec"
	"runtime"

	"rsc.io/qr"
)

// qrPage monta uma página HTML com o QR da url em tela cheia. A imagem PNG vai
// dentro da própria página (base64), então não precisa de nenhum outro arquivo.
func qrPage(url string) ([]byte, error) {
	code, err := qr.Encode(url, qr.M)
	if err != nil {
		return nil, fmt.Errorf("gerando o QR: %w", err)
	}
	png := base64.StdEncoding.EncodeToString(code.PNG())
	return []byte(fmt.Sprintf(qrPageHTML, png, html.EscapeString(url))), nil
}

const qrPageHTML = `<!doctype html>
<html lang="pt-BR">
<meta charset="utf-8">
<title>qrdrop</title>
<style>
  body { margin: 0; min-height: 100vh; display: flex; flex-direction: column;
         align-items: center; justify-content: center; gap: 2vh;
         background: #fff; color: #111; font-family: system-ui, sans-serif; }
  img { width: min(75vh, 90vw); image-rendering: pixelated; }
  p { margin: 0; font-size: 3vh; text-align: center; word-break: break-all; padding: 0 4vw; }
</style>
<p><strong>Escaneie com a câmera do celular</strong> (no mesmo Wi-Fi deste computador)</p>
<img src="data:image/png;base64,%s" alt="QR code do qrdrop">
<p>%s</p>
</html>
`

// openQRPage grava a página do QR num arquivo temporário e abre no navegador.
// O arquivo tem o token, então só o usuário pode lê-lo (os.CreateTemp cria com
// permissão 0600). cleanup apaga o arquivo; chame quando o qrdrop sair.
func openQRPage(url string) (cleanup func(), err error) {
	page, err := qrPage(url)
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp("", "qrdrop-*.html")
	if err != nil {
		return nil, fmt.Errorf("criando a página do QR: %w", err)
	}
	cleanup = func() { os.Remove(f.Name()) } // melhor esforço: é um arquivo temporário
	if _, err := f.Write(page); err != nil {
		f.Close()
		cleanup()
		return nil, fmt.Errorf("gravando a página do QR: %w", err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return nil, fmt.Errorf("gravando a página do QR: %w", err)
	}
	if err := openBrowser(f.Name()); err != nil {
		cleanup()
		return nil, fmt.Errorf("abrindo o navegador: %w", err)
	}
	return cleanup, nil
}

// openBrowser abre path no navegador padrão. Cada sistema tem o seu comando.
func openBrowser(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait() // só para o processo não ficar zumbi; o resultado não importa
	return nil
}

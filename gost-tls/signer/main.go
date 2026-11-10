// signer — HTTP-сервис подписи закрытым ключом информационной системы через КриптоПро csptest.
// Слушает только 127.0.0.1: снаружи к нему ходят через stunnel по ГОСТ TLS.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "адрес, на котором слушать")
	cspTest := flag.String("csptest", "/usr/local/bin/csptest-wrapper", "путь к csptest (обёртка подставляет PIN)")
	container := flag.String("container", "", "имя ключевого контейнера")
	maxBody := flag.Int64("max-body", 64<<10, "максимальный размер подписываемых данных, байт")
	signTimeout := flag.Duration("sign-timeout", 10*time.Second, "сколько ждать csptest")
	flag.Parse()

	if *container == "" {
		log.Fatal("не задан -container")
	}

	signer := CSPTestSigner{CSPTestPath: *cspTest, Container: *container}
	server := &http.Server{
		Addr:              *listen,
		Handler:           newHandler(signer, *maxBody, *signTimeout),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      *signTimeout + 10*time.Second,
	}

	log.Printf("signer слушает %s", *listen)
	log.Fatal(server.ListenAndServe())
}

// mTLS-клієнт: агент диспетчеризації, що надсилає сигнал тривоги.
package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8443", "адреса шлюзу")
	certs := flag.String("certs", "certs", "директорія із сертифікатами")
	msg := flag.String("msg", "CRITICAL_ERROR: Database connection timeout on node-04", "текст алерту")
	flag.Parse()

	fmt.Println("=== Агент диспетчеризації (mTLS Client) ===")

	cert, err := tls.LoadX509KeyPair(filepath.Join(*certs, "client.crt"), filepath.Join(*certs, "client.key"))
	if err != nil {
		log.Fatalf("[КЛІЄНТ] не вдалося завантажити client.crt/client.key: %v", err)
	}
	leaf, _ := x509.ParseCertificate(cert.Certificate[0])
	fmt.Printf("[КЛІЄНТ] Завантажено сертифікат клієнта: client.crt (CN=%s)\n", leaf.Subject.CommonName)

	caPEM, err := os.ReadFile(filepath.Join(*certs, "ca.crt"))
	if err != nil {
		log.Fatalf("[КЛІЄНТ] ca.crt: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		log.Fatal("[КЛІЄНТ] ca.crt не містить валідних сертифікатів")
	}

	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, RootCAs: pool, MinVersion: tls.VersionTLS13}

	fmt.Printf("[КЛІЄНТ] Підключення до шлюзу %s...\n", *addr)
	conn, err := tls.Dial("tcp", *addr, cfg)
	if err != nil {
		log.Fatalf("[КЛІЄНТ] ❌ mTLS-рукостискання не вдалося: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	// У TLS 1.3 помилку відхилення клієнтського сертифіката сервер повідомляє вже після Dial —
	// вона проявиться при першому читанні.
	fmt.Printf("[КЛІЄНТ] mTLS-рукостискання успішне. Використано протокол %s\n", tls.VersionName(conn.ConnectionState().Version))

	fmt.Printf("[КЛІЄНТ] Відправка алерту: %s\n", *msg)
	if _, err := fmt.Fprintf(conn, "%s\n", *msg); err != nil {
		log.Fatalf("[КЛІЄНТ] відправка: %v", err)
	}

	r := bufio.NewReader(conn)
	for i := 0; i < 2; i++ {
		line, err := r.ReadString('\n')
		if err != nil {
			log.Fatalf("[КЛІЄНТ] читання відповіді: %v", err)
		}
		if i == 1 || line != "" {
			fmt.Printf("[КЛІЄНТ] Відповідь від сервера: %s", line)
		}
	}
	fmt.Println("[КЛІЄНТ] Сесію успішно завершено.")
}

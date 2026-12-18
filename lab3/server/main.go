// mTLS-сервер: шлюз критичних сповіщень (Secure Alert Gateway).
package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kochmar/secure-alert-gateway/internal/emailservice"
)

type gateway struct {
	mail emailservice.Config
	to   string
}

func main() {
	listen := flag.String("listen", ":8443", "адреса mTLS-слухача")
	certs := flag.String("certs", "certs", "директорія із сертифікатами")
	smtpAddr := flag.String("smtp", envOr("SMTP_ADDR", "127.0.0.1:1025"), "адреса SMTP-сервера")
	from := flag.String("from", envOr("SMTP_FROM", "alert-gateway@internal.net"), "відправник листа")
	to := flag.String("to", envOr("SMTP_TO", "duty-engineer@internal.net"), "отримувач (черговий інженер)")
	flag.Parse()

	_, port, _ := net.SplitHostPort(*smtpAddr)
	fmt.Printf("=== Захищений шлюз критичних сповіщень (mTLS: %s, SMTP Target: %s) ===\n", strings.TrimPrefix(*listen, ":"), port)

	cert, err := tls.LoadX509KeyPair(filepath.Join(*certs, "server.crt"), filepath.Join(*certs, "server.key"))
	if err != nil {
		log.Fatalf("[СЕРВЕР] не вдалося завантажити server.crt/server.key: %v", err)
	}
	caPEM, err := os.ReadFile(filepath.Join(*certs, "ca.crt"))
	if err != nil {
		log.Fatalf("[СЕРВЕР] не вдалося прочитати ca.crt: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		log.Fatal("[СЕРВЕР] ca.crt не містить валідних PEM-сертифікатів")
	}
	fmt.Printf("[СЕРВЕР] Пул CA завантажено: ca.crt (%d сертифікат)\n", len(pool.Subjects())) //nolint:staticcheck

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
		MinVersion:   tls.VersionTLS13,
	}
	ln, err := tls.Listen("tcp", *listen, tlsCfg)
	if err != nil {
		log.Fatalf("[СЕРВЕР] listen: %v", err)
	}
	defer ln.Close()
	fmt.Printf("[СЕРВЕР] Слухач mTLS відкрито на порту %s\n", *listen)

	gw := &gateway{mail: emailservice.Config{
		Addr: *smtpAddr, From: *from,
		Username: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASS"),
	}, to: *to}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("[СЕРВЕР] accept: %v", err)
			continue
		}
		go gw.handle(conn)
	}
}

func (g *gateway) handle(conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	tc := conn.(*tls.Conn)
	// Рукостискання відбувається тут: при відсутньому/недійсному сертифікаті отримаємо помилку.
	if err := tc.Handshake(); err != nil {
		log.Printf("[ВІДХИЛЕНО] %s: TLS-рукостискання не пройдено: %v", remote, err)
		return
	}
	fmt.Printf("[ПІДКЛЮЧЕННЯ] Встановлено TLS-з'єднання від %s\n", remote)

	// Аудит Zero Trust
	state := tc.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		log.Printf("[ВІДХИЛЕНО] %s: відсутній клієнтський сертифікат", remote)
		return
	}
	peer := state.PeerCertificates[0]
	cn := peer.Subject.CommonName
	serial := strings.ToUpper(peer.SerialNumber.Text(16))
	fmt.Printf("[АУДИТ ZERO TRUST] Клієнт верифікований: CN=%s, Серійний номер=%s, Дійсний до=%s\n",
		cn, serial, peer.NotAfter.Format("2006-01-02"))

	// Читаємо одне повідомлення (рядок), обмежене за розміром.
	reader := bufio.NewReaderSize(conn, 4096)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		log.Printf("[ПОМИЛКА] %s: читання повідомлення: %v", remote, err)
		return
	}
	msg := strings.TrimSpace(line)
	if len(msg) > 2000 {
		msg = msg[:2000]
	}
	fmt.Printf("[ПОВІДОМЛЕННЯ] Отримано інцидент: %s\n", msg)
	fmt.Fprintf(conn, "[SERVER]: ALERT RECEIVED AND VERIFIED.\n")

	// Рівень 2-3: email-сповіщення
	fmt.Println("[SMTP] Формування MIME-повідомлення (HTML + вкладення incident_report.log)...")
	fmt.Printf("[SMTP] Надсилання email на %s через %s...\n", g.to, g.mail.Addr)
	inc := emailservice.Incident{
		Message: msg, ReceivedAt: time.Now(), RemoteAddr: remote,
		ClientCN: cn, ClientSerial: serial, ClientExpiry: peer.NotAfter,
	}
	if err := emailservice.SendIncident(g.mail, g.to, inc); err != nil {
		log.Printf("[SMTP] ❌ Помилка відправки: %v", err)
		fmt.Fprintf(conn, "[SERVER]: ALERT STORED, EMAIL DISPATCH FAILED\n")
		return
	}
	fmt.Println("[SMTP] ✅ Лист про аварію успішно доставлено до поштового шлюзу!")
	fmt.Fprintf(conn, "[SERVER]: ALERT PROCESSED AND DISPATCHED\n")
	fmt.Println("[ВІДПОВІДЬ] Клієнту надіслано статус: [SERVER]: ALERT PROCESSED AND DISPATCHED")
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

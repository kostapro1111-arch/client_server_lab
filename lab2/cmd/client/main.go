// Тестовий клієнт: TCP-термінал або відправник UDP-датаграм.
//
//	go run ./cmd/client -mode tcp -addr localhost:9000
//	go run ./cmd/client -mode udp -addr localhost:9001 -msg "temp=24.5;press=750"
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	mode := flag.String("mode", "tcp", "режим: tcp або udp")
	addr := flag.String("addr", "localhost:9000", "адреса сервера host:port")
	msg := flag.String("msg", "", "вміст UDP-датаграми")
	flag.Parse()

	switch *mode {
	case "tcp":
		runTCP(*addr)
	case "udp":
		runUDP(*addr, *msg)
	default:
		log.Fatalf("невідомий режим %q (tcp або udp)", *mode)
	}
}

func runTCP(addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("не вдалося підключитися: %v", err)
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(os.Stdout, conn) // виводимо все, що надсилає сервер
		fmt.Println("[КЛІЄНТ] З'єднання закрито сервером")
		close(done)
	}()

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			if _, err := fmt.Fprintf(conn, "%s\n", scanner.Text()); err != nil {
				return
			}
		}
		conn.Close() // кінець введення (Ctrl+Z / Ctrl+D)
	}()

	<-done
}

func runUDP(addr, msg string) {
	conn, err := net.Dial("udp", addr)
	if err != nil {
		log.Fatalf("помилка UDP: %v", err)
	}
	defer conn.Close()
	n, err := conn.Write([]byte(msg))
	if err != nil {
		log.Fatalf("не вдалося надіслати: %v", err)
	}
	fmt.Printf("[КЛІЄНТ] Надіслано %d байт на %s\n", n, addr)
}

package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"time"
)

const addr = ":9000"

const helpText = "Доступні команди: ECHO <повідомлення>, TIME, CLOSE, QUIT"

func main() {
	fmt.Println("=== Мережевий сервіс диспетчеризації (TCP: 9000) ===")

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("[СЕРВЕР] Не вдалося відкрити порт %s: %v", addr, err)
	}
	defer listener.Close()
	fmt.Println("[СЕРВЕР] TCP-слухач успішно відкрито на порту 9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[СЕРВЕР] Помилка прийому з'єднання: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	fmt.Printf("[ПІДКЛЮЧЕННЯ] Новий клієнт підключився: %s\n", remote)
	defer fmt.Printf("[ВІДКЛЮЧЕННЯ] Клієнт від'єднався: %s\n", remote)

	send(conn, "[СЕРВЕР] Ласкаво просимо до мережевого сервісу диспетчеризації!")
	send(conn, "[СЕРВЕР] "+helpText)

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		cmd, arg, _ := strings.Cut(line, " ")
		switch strings.ToUpper(cmd) {
		case "ECHO":
			send(conn, "[ECHO]: "+arg)
		case "TIME":
			send(conn, "[TIME]: "+time.Now().Format(time.RFC3339))
		case "CLOSE", "QUIT":
			send(conn, "[СЕРВЕР] До побачення!")
			return
		default:
			send(conn, fmt.Sprintf("[ПОМИЛКА] Невідома команда %q. %s", cmd, helpText))
		}
	}
}

func send(conn net.Conn, msg string) {
	_, _ = conn.Write([]byte(msg + "\n"))
}

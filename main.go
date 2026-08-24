package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	host := "127.0.0.1"
	ports := "22,80,443,3306,5432,6379,8080,9090"
	if len(os.Args) > 1 {
		host = os.Args[1]
	}
	if len(os.Args) > 2 {
		ports = os.Args[2]
	}
	fmt.Printf("scanning %s\n\n", host)
	openCount := 0
	for _, ps := range strings.Split(ports, ",") {
		p, err := strconv.Atoi(strings.TrimSpace(ps))
		if err != nil {
			continue
		}
		addr := fmt.Sprintf("%s:%d", host, p)
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			fmt.Printf("  %-22s closed\n", addr)
			continue
		}
		fmt.Printf("  %-22s OPEN", addr)
		// banner grab
		buf := make([]byte, 256)
		conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, _ := conn.Read(buf)
		if n > 0 {
			banner := strings.TrimSpace(string(buf[:n]))
			if len(banner) > 40 {
				banner = banner[:40]
			}
			fmt.Printf("  banner: %s", banner)
		}
		fmt.Println()
		conn.Close()
		openCount++
	}
	fmt.Printf("\n%d open, %d total scanned\n", openCount, len(strings.Split(ports, ",")))
}

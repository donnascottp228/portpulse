package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

const version = "0.1.0"

func main() {
	host := flag.String("host", "127.0.0.1", "Target hostname or IP address")
	port := flag.Int("port", 80, "Target TCP port to probe")
	timeoutMs := flag.Int("timeout", 1500, "Connection timeout in milliseconds")
	showVersion := flag.Bool("version", false, "Display version information")

	flag.Parse()

	if *showVersion {
		fmt.Printf("portpulse version %s\n", version)
		os.Exit(0)
	}

	if *port <= 0 || *port > 65535 {
		fmt.Fprintf(os.Stderr, "Error: invalid port number %d (must be 1-65535)\n", *port)
		os.Exit(1)
	}

	address := net.JoinHostPort(*host, fmt.Sprintf("%d", *port))
	timeout := time.Duration(*timeoutMs) * time.Millisecond

	fmt.Printf("[portpulse] Probing %s...\n", address)

	start := time.Now()
	conn, err := net.DialTimeout("tcp", address, timeout)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("Status:  CLOSED / UNREACHABLE\n")
		fmt.Printf("Reason:  %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	latencyMs := float64(elapsed.Microseconds()) / 1000.0
	fmt.Printf("Status:  OPEN\n")
	fmt.Printf("Latency: %.2f ms\n", latencyMs)
}

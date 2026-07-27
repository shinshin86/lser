package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
)

func localIPs() ([]string, error) {
	netInterfaceAddresses, err := net.InterfaceAddrs()
	if err != nil {
		return nil, fmt.Errorf("get interface addresses: %w", err)
	}

	var ips []string
	for _, addrs := range netInterfaceAddresses {
		networkIP, ok := addrs.(*net.IPNet)

		if ok && !networkIP.IP.IsLoopback() && networkIP.IP.To4() != nil {
			ips = append(ips, networkIP.IP.String())
		}
	}

	return ips, nil
}

func main() {
	var p = flag.Int("p", 3000, "port number")
	var showVersion = flag.Bool("version", false, "show version")
	flag.Parse()

	if *showVersion {
		version := "(devel)"
		if buildInfo, ok := debug.ReadBuildInfo(); ok && buildInfo.Main.Version != "" {
			version = buildInfo.Main.Version
		}
		fmt.Printf("lser %s\n", version)
		return
	}

	serveDir := flag.Arg(0)
	if serveDir == "" {
		serveDir = "."
	}

	serveDirInfo, err := os.Stat(serveDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[lser] failed to access serving directory %q: %v\n", serveDir, err)
		os.Exit(1)
	}
	if !serveDirInfo.IsDir() {
		fmt.Fprintf(os.Stderr, "[lser] serving path is not a directory: %q\n", serveDir)
		os.Exit(1)
	}

	port := strconv.Itoa(*p)
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[lser] failed to start local server: %v\n", err)
		os.Exit(1)
	}
	actualPort := listener.Addr().(*net.TCPAddr).Port

	fs := http.FileServer(http.Dir(serveDir))
	http.Handle("/", fs)
	fmt.Println("[lser] Start local server")
	fmt.Printf("[lser] Serving %s\n", serveDir)
	fmt.Println("----- YOUR LOCAL URL -----")
	fmt.Printf("http://localhost:%d\n", actualPort)

	ips, err := localIPs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[lser] warning: failed to get local IP addresses: %v\n", err)
	} else if len(ips) == 0 {
		fmt.Fprintln(os.Stderr, "[lser] warning: no local IPv4 addresses found")
	} else {
		for _, ip := range ips {
			fmt.Printf("http://%s:%d\n", ip, actualPort)
		}
	}

	if err := http.Serve(listener, nil); err != nil {
		fmt.Fprintf(os.Stderr, "[lser] failed to serve: %v\n", err)
		os.Exit(1)
	}
}

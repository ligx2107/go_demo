package netdemo

import (
	"fmt"
	"io"
	"net"
)

func server(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}

		go func(conn net.Conn) {
			defer conn.Close()
			_, _ = conn.Write([]byte("hello world"))
		}(conn)
	}
}

func client(addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	all, err1 := io.ReadAll(conn)
	if err1 != nil {
		panic(err1)
	}
	fmt.Println("accept data: ", string(all))
}

func TestNet() {
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		panic(err)
	}

	defer listener.Close()

	go server(listener)
	client(listener.Addr().String())
}

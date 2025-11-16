package main

import (
	"os"
	"os/signal"
	"syscall"
)

func worker(fd int, c chan int) {
	buff := make([]byte, 1024)

	for {
		/* TODO: Show connected client socket addr */
		nfd, _, err := syscall.Accept(fd)
		if err != nil {
			println("failed to accept connection: ", err.Error())
			c <- -1
			return
		}

		for {
			n, err := syscall.Read(nfd, buff)
			if err != nil {
				println("failed to read data: ", err.Error())
				break
			}

			if n > 0 {
				println(n)

				_, err = syscall.Write(nfd, buff[:n])
				if err != nil {
					println("failed to write data: ", err.Error())
					break
				}
			}

			syscall.Close(nfd)
			break
		}
	}
}

func main() {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
	if err != nil {
		panic(err)
	}
	defer syscall.Close(fd)

	/* TODO: Read abot time_wite after socket closed */
	if err := syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
		panic(err)
	}

	/* TODO: Network to host*/
	sockaddr := syscall.SockaddrInet4{
		Port: 8000,
		Addr: [4]byte{0, 0, 0, 0},
	}

	if err := syscall.Bind(fd, &sockaddr); err != nil {
		panic(err)
	}

	if err := syscall.Listen(fd, 0); err != nil {
		panic(err)
	}

	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, os.Interrupt)

	doneCh := make(chan int, 1)
	go worker(fd, doneCh)

outer:
	for {
		select {
		case signal := <-sigchan:
			println("accepted signal: ", signal)
			break outer
		case code := <-doneCh:
			println("done: ", code)
			break outer
		}
	}

	close(sigchan)
	close(doneCh)

	println("exiting")
}

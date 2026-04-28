package main

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/quic-go/quic-go"
)

type PassThru struct {
	io.Writer
	Total   int64
	Current int64
	Label   string
}

func (pt *PassThru) Write(p []byte) (int, error) {
	n, err := pt.Writer.Write(p)
	pt.Current += int64(n)
	percentage := float64(pt.Current) / float64(pt.Total) * 100
	fmt.Printf("\r%s: %.2f%%", pt.Label, percentage)
	return n, err
}

func main() {
	cert, _ := tls.LoadX509KeyPair("cert.pem", "key.pem")
	tlsConf := &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"quic-echo-example"},
	}

	listener, _ := quic.ListenAddr("127.0.0.1:4242", tlsConf, nil)
	fmt.Println("🚀 Server running at 127.0.0.1:4242")

	for {
		conn, _ := listener.Accept(context.Background())
		go func() {
			fmt.Printf("New connection: %s\n", conn.RemoteAddr())

			stream, err := conn.AcceptStream(context.Background())
			if err != nil {
				return
			}
			// Keep this! It only closes the stream, not the whole connection.
			defer stream.Close()

			signal := make([]byte, 1)
			stream.Read(signal)

			var filePath string
			switch signal[0] {
			case 1:
				filePath = "img.jpg"
			case 2:
				filePath = "video.mp4"
			default:
				fmt.Println("Invalid request")
				return
			}

			file, err := os.Open(filePath)
			if err != nil {
				log.Printf("File not found: %v", err)
				binary.Write(stream, binary.LittleEndian, int64(0))
				return
			}
			defer file.Close()

			fi, _ := file.Stat()
			fileSize := fi.Size()

			binary.Write(stream, binary.LittleEndian, fileSize)

			proxy := &PassThru{
				Writer: stream,
				Total:  fileSize,
				Label:  "Uploading... " + filePath,
			}
			io.Copy(proxy, file)
			fmt.Printf("\nSent %s to %s\n", filePath, conn.RemoteAddr())
		}()
	}
}

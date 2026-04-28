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
	tlsConf := &tls.Config{
		InsecureSkipVerify: true,
		NextProtos:         []string{"quic-echo-example"},
	}

	fmt.Println("Connecting...")

	conn, err := quic.DialAddr(context.Background(), "127.0.0.1:4242", tlsConf, nil)
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.CloseWithError(0, "")

	stream, err := conn.OpenStreamSync(context.Background())
	if err != nil {
		log.Fatalf("Could not open stream: %v", err)
	}
	defer stream.Close()

	fmt.Println("== QUIC SERVER  CONNECTED ==")
	fmt.Println("----------------------------")
	fmt.Println("What would you like to download?")
	fmt.Println("1. Image (img.jpg)")
	fmt.Println("2. Video (video.mp4)")
	fmt.Print("Selection: ")

	var choice byte
	_, err = fmt.Scanf("%d", &choice)
	if err != nil || (choice != 1 && choice != 2) {
		log.Fatal("Invalid selection. Please enter 1 or 2.")
	}

	var saveAs string
	if choice == 1 {
		saveAs = "downloaded_image.jpg"
	} else {
		saveAs = "downloaded_video.mp4"
	}

	stream.Write([]byte{choice})

	var fileSize int64
	err = binary.Read(stream, binary.LittleEndian, &fileSize)
	if err != nil || fileSize <= 0 {
		log.Fatal("Server error: File not found or empty.")
	}

	fmt.Printf("\nFile size: %.2f MB\n", float64(fileSize)/(1024*1024))

	outFile, err := os.Create(saveAs)
	if err != nil {
		log.Fatalf("Could not create file: %v", err)
	}
	defer outFile.Close()

	proxy := &PassThru{
		Writer: outFile,
		Total:  fileSize,
		Label:  "Downloading...",
	}

	_, err = io.Copy(proxy, stream)
	if err != nil {
		log.Printf("\nDownload interrupted: %v", err)
		return
	}

	fmt.Printf("\nFile Downloaded! Saved as: %s\n", saveAs)
}

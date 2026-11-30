// Package rcon is a client of the Source RCON protocol, which the Factorio server speaks.
package rcon

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// The packet types the client uses.
const (
	typeCommand int32 = 2
	typeAuth    int32 = 3
)

const (
	timeout = 30 * time.Second
	// A packet holds at least the request id, the type and two closing zero bytes
	minSize = 10
	maxSize = 64 * 1024 * 1024
)

// SClient is a connection to a server that is logged in.
type SClient struct {
	connection net.Conn
	nextID     int32
}

// Dial connects to the server at address and logs in with the password.
func Dial(address string, password string) (*SClient, error) {
	var connection, err = net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return nil, fmt.Errorf("cannot reach the server on %s: %v", address, err)
	}

	var client = &SClient{connection: connection, nextID: 1}
	var id, sendErr = client.send(typeAuth, password)
	if sendErr != nil {
		client.Close()
		return nil, sendErr
	}

	var responseID, _, receiveErr = client.receive()
	if receiveErr != nil {
		client.Close()
		return nil, receiveErr
	}
	if responseID != id {
		client.Close()
		return nil, errors.New("the server refused the RCON password")
	}

	return client, nil
}

func (this *SClient) Close() error {
	return this.connection.Close()
}

// Command sends a console command, like /help or /silent-command, and returns the answer.
func (this *SClient) Command(text string) (string, error) {
	var _, err = this.send(typeCommand, text)
	if err != nil {
		return "", err
	}

	var _, body, receiveErr = this.receive()
	return body, receiveErr
}

// Send sends a console command without waiting for an answer, for a command after which the server goes away.
func (this *SClient) Send(text string) error {
	var _, err = this.send(typeCommand, text)
	return err
}

// Encode returns a packet: its size, request id, type, body and two closing zero bytes. The size does not count itself.
func Encode(id int32, kind int32, body string) []byte {
	var packet = binary.LittleEndian.AppendUint32(nil, uint32(len(body)+minSize))
	packet = binary.LittleEndian.AppendUint32(packet, uint32(id))
	packet = binary.LittleEndian.AppendUint32(packet, uint32(kind))
	packet = append(packet, body...)
	return append(packet, 0, 0)
}

// Decode reads the next packet from reader and returns its request id and body.
func Decode(reader io.Reader) (int32, string, error) {
	var header = make([]byte, 4)
	var _, err = io.ReadFull(reader, header)
	if err != nil {
		return 0, "", err
	}

	var size = int(binary.LittleEndian.Uint32(header))
	if size < minSize || size > maxSize {
		return 0, "", fmt.Errorf("the server sent a packet of %d bytes, which is not RCON", size)
	}

	var packet = make([]byte, size)
	_, err = io.ReadFull(reader, packet)
	if err != nil {
		return 0, "", err
	}

	var id = int32(binary.LittleEndian.Uint32(packet[:4]))
	return id, string(packet[8 : size-2]), nil
}

func (this *SClient) send(kind int32, body string) (int32, error) {
	var id = this.nextID
	this.nextID++

	var err = this.connection.SetDeadline(time.Now().Add(timeout))
	if err != nil {
		return id, err
	}
	_, err = this.connection.Write(Encode(id, kind, body))

	return id, err
}

func (this *SClient) receive() (int32, string, error) {
	var err = this.connection.SetDeadline(time.Now().Add(timeout))
	if err != nil {
		return 0, "", err
	}

	var id, body, decodeErr = Decode(this.connection)
	if decodeErr != nil {
		return 0, "", fmt.Errorf("the server closed the RCON connection: %v", decodeErr)
	}

	return id, body, nil
}

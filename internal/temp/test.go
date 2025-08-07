package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

func EncodeData(id, offset, size int64) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, id)
	binary.Write(buf, binary.BigEndian, offset)
	binary.Write(buf, binary.BigEndian, size)
	return buf.Bytes()
}

func DecodeData(data []byte) (int64, int64, int64, error) {
	if len(data) < 24 {
		return 0, 0, 0, fmt.Errorf("data too short to decode")
	}
	buf := bytes.NewBuffer(data)
	var id, offset, size int64
	if err := binary.Read(buf, binary.BigEndian, &id); err != nil {
		return 0, 0, 0, fmt.Errorf("error reading id: %v", err)
	}
	if err := binary.Read(buf, binary.BigEndian, &offset); err != nil {
		return 0, 0, 0, fmt.Errorf("error reading offset: %v", err)
	}
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return 0, 0, 0, fmt.Errorf("error reading size: %v", err)
	}
	return id, offset, size, nil
}

func IdDecode(data []byte) (int64, error) {
	buf := bytes.NewBuffer(data)
	var id int64
	if err := binary.Read(buf, binary.BigEndian, &id); err != nil {
		return -1, fmt.Errorf("id not found")
	}
	return id, nil
}

func main() {
	encodeId := EncodeData(100000, 100, 2)
	println("Encoded Data:", encodeId)
	id, err := IdDecode(encodeId)
	if err != nil {
		println("unable to find id")
	}
	println(id)
}

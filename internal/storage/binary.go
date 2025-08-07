package storage

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	idgenerator "queue/internal/util/idgenrator"
	"time"
)

type BinaryStorage struct {
	path      string
	dataPath  string
	indexPath string
}
type BinaryTimeStamp struct {
	Timestamp time.Time `json:"timestamp"`
	Index     int64     `json:"index"`
	Size      int64     `json:"size"`
	Offset    int64     `json:"offset"`
	Value     string    `json:"value"`
}

func NewBinaryStorage(path string) *BinaryStorage {
	curDir, err := os.Getwd()
	if err != nil {
		panic("Failed to get current working directory: " + err.Error())
	}
	dataPath := curDir + "/" + path + "/data.csv"
	indexPath := curDir + "/" + path + "/index.bin"
	dirPath := curDir + "/" + path
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			panic("Failed to create directory: " + err.Error())
		}

	}
	if _, err := os.Stat(dataPath); os.IsNotExist(err) {
		if _, err := os.Create(dataPath); err != nil {
			panic("Failed to create data file: " + err.Error())
		}
	}
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		if _, err := os.Create(indexPath); err != nil {
			panic("Failed to create index file: " + err.Error())
		}
	}
	return &BinaryStorage{
		path:      path,
		dataPath:  dataPath,
		indexPath: indexPath,
	}
}

func (s *BinaryStorage) WriteData(data string) error {
	datafile, err := os.OpenFile(s.dataPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer datafile.Close()
	offset, err := datafile.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := datafile.WriteString(data + "\n"); err != nil {
		return err
	}
	indexFile, err := os.OpenFile(s.indexPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer indexFile.Close()

	size := int64(len(data) + 1)
	id := idgenerator.Generate()
	println("id->", id)
	err = binary.Write(indexFile, binary.LittleEndian, id)
	if err != nil {
		return fmt.Errorf("error writing id: %v", err)
	}
	err = binary.Write(indexFile, binary.LittleEndian, offset)
	if err != nil {
		return fmt.Errorf("error writing offset: %v", err)
	}
	err = binary.Write(indexFile, binary.LittleEndian, size)
	if err != nil {
		return fmt.Errorf("error writing size: %v", err)
	}
	return nil
}

func (s *BinaryStorage) ReadData(id int64) (string, error) {
	file, err := os.OpenFile(s.indexPath, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println("Error reading index file:", err)
		return "", err
	}
	_, offset, size, err := s.binarySearch(file, 24, id)

	if err != nil {
		return "", err
	}
	fileData, err := os.OpenFile(s.dataPath, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println("Error reading data file:", err)
		return "", err
	}
	defer fileData.Close()

	if _, err := fileData.Seek(int64(offset), io.SeekStart); err != nil {
		return "", fmt.Errorf("error seeking to offset %d: %v", offset, err)
	}
	data := make([]byte, size)
	if _, err := fileData.Read(data); err != nil {
		return "", fmt.Errorf("error reading data at offset %d: %v", offset, err)
	}
	return string(data), nil
}

func (s *BinaryStorage) ReadDataRange(start, end time.Time) ([]BinaryTimeStamp, error) {
	indexFile, err := os.OpenFile(s.indexPath, os.O_RDONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("error opening index file: %v", err)
	}
	defer indexFile.Close()

	dataFile, err := os.OpenFile(s.dataPath, os.O_RDONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("error opening data file: %v", err)
	}
	defer dataFile.Close()

	results, err := s.binarySearchRangeBased(indexFile, dataFile, 24, start, end)
	if err != nil {
		return nil, fmt.Errorf("error searching range: %v", err)
	}
	return results, nil
}

func (s *BinaryStorage) binarySearch(file *os.File, jumpSize, id int64) (int64, int64, int64, error) {
	var offset, size int64
	totalSize, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error seeking to end of file: %v", err)
	}
	totalSize /= jumpSize
	low, high := int64(0), totalSize
	for low <= high {
		mid := low + (high-low)/2
		if _, err := file.Seek(mid*jumpSize, io.SeekStart); err != nil {
			return 0, 0, 0, fmt.Errorf("error seeking to mid %d: %v", err)
		}
		data := make([]byte, jumpSize)
		if _, err := file.Read(data); err != nil {
			return 0, 0, 0, fmt.Errorf("error reading data at mid %d: %v", mid, err)
		}
		currentId, err := s.IdDecode(data)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("error decoding id at mid %d: %v", mid, err)
		}
		if id == currentId {
			println("Found ID:", currentId)
			return s.DecodeData(data)
		} else if id < currentId {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return id, offset, size, nil
}

func (s *BinaryStorage) EncodeData(id, offset, size int64) []byte {
	buf := new(bytes.Buffer)
	binary.Write(buf, binary.BigEndian, id)
	binary.Write(buf, binary.BigEndian, offset)
	binary.Write(buf, binary.BigEndian, size)
	return buf.Bytes()
}

func (s *BinaryStorage) DecodeData(data []byte) (int64, int64, int64, error) {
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

func (s *BinaryStorage) binarySearchRangeBased(indexFile *os.File, dataFile *os.File, jumpSize int64, start, end time.Time) ([]BinaryTimeStamp, error) {
	totalSize, err := indexFile.Seek(0, io.SeekEnd)
	if err != nil {
		return nil, fmt.Errorf("error seeking to end of file: %v", err)
	}
	totalSize /= jumpSize
	var results []BinaryTimeStamp
	low, high := int64(0), totalSize
	var first int64 = -1
	for low <= high {
		mid := low + (high-low)/2
		if _, err := indexFile.Seek(mid*jumpSize, io.SeekStart); err != nil {
			return nil, fmt.Errorf("error seeking to mid %d: %v", mid, err)
		}
		data := make([]byte, jumpSize)
		if _, err := indexFile.Read(data); err != nil {
			return nil, fmt.Errorf("error reading data at mid %d: %v", mid, err)
		}
		currentId, err := s.IdDecode(data)
		if err != nil {
			return nil, fmt.Errorf("error decoding id at mid %d: %v", mid, err)
		}
		timestamp, _, _ := idgenerator.Decode(currentId)
		timUnix := time.UnixMilli(timestamp)
		if timUnix.After(start) {
			first = mid
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	if first == -1 {
		return results, nil
	}
	// Find the last index <= end
	low, high = 0, totalSize
	var last int64 = -1
	for low <= high {
		mid := low + (high-low)/2
		if _, err := indexFile.Seek(mid*jumpSize, io.SeekStart); err != nil {
			return nil, fmt.Errorf("error seeking to mid %d: %v", mid, err)
		}
		data := make([]byte, jumpSize)
		if _, err := indexFile.Read(data); err != nil {
			return nil, fmt.Errorf("error reading data at mid %d: %v", mid, err)
		}
		currentId, err := s.IdDecode(data)
		if err != nil {
			return nil, fmt.Errorf("error decoding id at mid %d: %v", mid, err)
		}
		timestamp, _, _ := idgenerator.Decode(currentId)
		timeUnix := time.UnixMilli(timestamp)
		if timeUnix.Before(end) {
			last = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if last == -1 || last < first {
		return results, nil
	}

	for i := first; i <= last; i++ {
		_, err := indexFile.Seek(i*jumpSize, io.SeekStart)
		if err != nil {
			return nil, fmt.Errorf("error seeking to index %d: %v", i,
				err)
		}
		data := make([]byte, jumpSize)
		if _, err := indexFile.Read(data); err != nil {
			return nil, fmt.Errorf("error reading data at index %d: %v", i, err)
		}
		idInt, offset, size, err := s.DecodeData(data)
		if err != nil {
			return nil, err
		}
		dataFile.Seek(int64(offset), io.SeekStart)
		value := make([]byte, size)
		if _, err := dataFile.Read(value); err != nil {
			return nil, fmt.Errorf("error reading data at offset %d: %v", offset, err)
		}
		timestamp, _, _ := idgenerator.Decode(idInt)
		timeUnix := time.UnixMilli(timestamp)
		results = append(results, BinaryTimeStamp{
			Timestamp: timeUnix,
			Index:     idInt,
			Size:      size,
			Offset:    offset,
			Value:     string(value),
		})
	}
	return results, nil
}

func (s *BinaryStorage) IdDecode(data []byte) (int64, error) {
	buf := bytes.NewBuffer(data)
	var id int64
	if err := binary.Read(buf, binary.BigEndian, &id); err != nil {
		return -1, fmt.Errorf("id not found")
	}
	return id, nil
}

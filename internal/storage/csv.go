package main

import (
	"fmt"
	"io"
	"os"
	idgenerator "queue/internal/util/idgenrator"
	"strconv"
	"strings"
)

type CSVStorage struct {
	path      string
	dataPath  string
	indexPath string
}

type TimeStamp struct {
	Timestamp int    `json:"timestamp"`
	Index     int    `json:"index"`
	Size      int    `json:"size"`
	Offset    int    `json:"offset"`
	Value     string `json:"value"`
}

func NewCSVStorage(path string) *CSVStorage {
	curDir, err := os.Getwd()
	if err != nil {
		panic("Failed to get current working directory: " + err.Error())
	}
	dataPath := curDir + "/" + path + "/data.csv"
	indexPath := curDir + "/" + path + "/index.csv"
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
	return &CSVStorage{
		path:      path,
		dataPath:  dataPath,
		indexPath: indexPath,
	}
}
func (s *CSVStorage) WriteData(data string) error {
	f, err := os.OpenFile(s.dataPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	offset, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(data + "\n"); err != nil {
		return err
	}
	defer f.Close()
	fi, err := os.OpenFile(s.indexPath, os.O_APPEND|os.O_WRONLY, 0644)
	size := int64(len(data) + 1)
	if err != nil {
		return err
	}
	if _, err := fi.WriteString(fmt.Sprint(idgenerator.Generate()) + "," + fmt.Sprint(offset) + "," + fmt.Sprint(size) + "\n"); err != nil {
		defer fi.Close()
		return nil
	}
	defer fi.Close()
	return nil
}

func (s *CSVStorage) ReadData(id int64) (string, error) {
	file, err := os.ReadFile(s.indexPath)
	if err != nil {
		fmt.Println("Error reading index file:", err)
		return "", err
	}
	fileLines := strings.Split(string(file), "\n")
	if len(fileLines) > 0 {
		fileLines = fileLines[:len(fileLines)-1]
	}
	println("fileLines", fileLines)
	_, offset, size, err := s.binarySearch(fileLines, id)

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

func (s *CSVStorage) ReadDataRange(start, end int64) ([]TimeStamp, error) {
	file, err := os.ReadFile(s.indexPath)
	if err != nil {
		fmt.Println("Error reading index file:", err)
		return nil, err
	}
	fileLines := strings.Split(string(file), "\n")
	if len(fileLines) > 0 {
		fileLines = fileLines[:len(fileLines)-1]
	}
	println("fileLines", fileLines)

	if err != nil {
		return nil, err
	}
	fileData, err := os.OpenFile(s.dataPath, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println("Error reading data file:", err)
		return nil, err
	}
	defer fileData.Close()
	results, err := s.binarySearchRangeBased(fileLines, fileData, start, end)
	if err != nil {
		return nil, fmt.Errorf("error searching range: %v", err)
	}

	return results, nil
}

func (s *CSVStorage) decodeString(data string) (int, int, int, error) {
	parts := strings.Split(data, ",")
	if len(parts) < 3 {
		return -1, -1, -1, fmt.Errorf("invalid data format: %s", data)
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		return -1, -1, -1, fmt.Errorf("invalid id format: %s", parts[0])
	}
	offset, err := strconv.Atoi(parts[1])
	if err != nil {
		return -1, -1, -1, fmt.Errorf("invalid offset format: %s", parts[1])
	}
	size, err := strconv.Atoi(parts[2])
	if err != nil {
		return -1, -1, -1, fmt.Errorf("invalid size format: %s", parts[2])
	}
	return id, offset, size, nil
}

func (s *CSVStorage) binarySearchRangeBased(lines []string, file *os.File, start, end int64) ([]TimeStamp, error) {

	var results []TimeStamp
	n := len(lines)

	low, high := 0, n-1
	first := -1
	for low <= high {
		mid := low + (high-low)/2
		idInt, err := strconv.ParseInt(strings.Split(lines[mid], ",")[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid id format: %s", lines[mid])
		}
		timestamp, _, _ := idgenerator.Decode(idInt)
		if timestamp >= start {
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
	low, high = 0, n-1
	last := -1
	for low <= high {
		mid := low + (high-low)/2
		idInt, err := strconv.ParseInt(strings.Split(lines[mid], ",")[0], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid id format: %s", lines[mid])
		}
		timestamp, _, _ := idgenerator.Decode(idInt)
		if timestamp <= end {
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
		line := lines[i]
		idInt, offset, size, err := s.decodeString(line)
		if err != nil {
			return nil, err
		}
		file.Seek(int64(offset), io.SeekStart)
		value := make([]byte, size)
		if _, err := file.Read(value); err != nil {
			return nil, fmt.Errorf("error reading data at offset %d: %v", offset, err)
		}
		results = append(results, TimeStamp{
			Timestamp: idInt,
			Index:     idInt,
			Size:      size,
			Offset:    offset,
			Value:     string(value),
		})
	}
	return results, nil
}

func (s *CSVStorage) binarySearch(lines []string, id int64) (int, int, int, error) {
	low, high := 0, len(lines)-1
	for low <= high {
		mid := low + (high-low)/2
		line := strings.Split(lines[mid], ",")
		if len(line) < 3 {
			return -1, -1, -1, fmt.Errorf("invalid line format: %s", lines[mid])
		}
		idInt, err := strconv.Atoi(line[0])
		if err != nil {
			println("Error converting id:", idInt)
			return -1, -1, -1, fmt.Errorf("invalid id format: %s", line[0])
		}
		id64 := int64(idInt)
		println("compare it ", id64, id)
		if id == id64 {
			return s.decodeString(lines[mid])
		} else if id < id64 {
			println("searching left", low, mid-1)
			high = mid - 1
		} else {
			println("searching right", mid+1, high)
			low = mid + 1
		}
	}
	return -1, -1, -1, fmt.Errorf("id not found: %d", id)
}

func main() {
	fmt.Println("CSV Storage initialized.")
	storage := NewCSVStorage("storage")
	data, err := storage.ReadDataRange(1754410172173, 1754410172173)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, item := range data {
		fmt.Printf("index: %d,Value: %s", item.Offset, item.Value)
	}
	// fmt.Println("Read data:", data)
}

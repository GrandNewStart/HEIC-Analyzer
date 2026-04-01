package main

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

// Box represents a generic ISOBMFF box structure
type Box struct {
	Type     string `json:"type"`
	Size     uint64 `json:"size"`
	Data     string `json:"data,omitempty"`
	Children []Box  `json:"children,omitempty"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input.heic> [output.json] [extractData: true/false]")
		return
	}

	inputPath := os.Args[1]

	// Default output path
	outputPath := "result.json"
	if len(os.Args) >= 3 {
		outputPath = os.Args[2]
	}

	// Default extractData boolean
	extractData := false
	if len(os.Args) >= 4 {
		val, err := strconv.ParseBool(os.Args[3])
		if err == nil {
			extractData = val
		}
	}

	file, err := os.Open(inputPath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	fileInfo, _ := file.Stat()

	architecture, err := parseBoxes(file, 0, fileInfo.Size(), extractData)
	if err != nil && err != io.EOF {
		fmt.Printf("Error parsing: %v\n", err)
		return
	}

	jsonData, _ := json.MarshalIndent(architecture, "", "  ")
	err = os.WriteFile(outputPath, jsonData, 0644)
	if err != nil {
		fmt.Printf("Error saving JSON: %v\n", err)
		return
	}

	fmt.Printf("Success! Data extraction: %t. Saved to: %s\n", extractData, outputPath)
}

func parseBoxes(r io.ReaderAt, startOffset int64, maxOffset int64, extract bool) ([]Box, error) {
	var boxes []Box
	currentOffset := startOffset

	for currentOffset < maxOffset {
		header := make([]byte, 8)
		_, err := r.ReadAt(header, currentOffset)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		size := uint64(binary.BigEndian.Uint32(header[0:4]))
		boxType := string(header[4:8])
		realSize := size
		headerSize := int64(8)

		if size == 1 {
			largeSizeBuf := make([]byte, 8)
			r.ReadAt(largeSizeBuf, currentOffset+8)
			realSize = binary.BigEndian.Uint64(largeSizeBuf)
			headerSize = 16
		} else if size == 0 {
			realSize = uint64(maxOffset - currentOffset)
		}

		box := Box{
			Type: boxType,
			Size: realSize,
		}

		// If extraction is requested and it's NOT a container, grab the raw data
		if extract && !isContainer(boxType) {
			dataSize := int64(realSize) - headerSize
			if dataSize > 0 {
				dataBuf := make([]byte, dataSize)
				r.ReadAt(dataBuf, currentOffset+headerSize)
				box.Data = base64.StdEncoding.EncodeToString(dataBuf)
			}
		}

		// Recursively parse containers
		if isContainer(boxType) {
			childStart := currentOffset + headerSize
			if boxType == "meta" {
				childStart += 4
			}
			childEnd := currentOffset + int64(realSize)
			children, _ := parseBoxes(r, childStart, childEnd, extract)
			box.Children = children
		}

		boxes = append(boxes, box)
		currentOffset += int64(realSize)
	}
	return boxes, nil
}

func isContainer(t string) bool {
	containers := map[string]bool{
		"meta": true, "iprp": true, "ipco": true,
		"grpl": true, "trak": true, "moov": true,
	}
	return containers[t]
}

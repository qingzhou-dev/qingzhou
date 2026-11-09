package cardparser

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"qingzhou/server/internal/model"
	"time"
)

// ExportWorldPackageJSON serializes a World into the official Qingzhou World Package (QWP-1.0) specification
func ExportWorldPackageJSON(world *model.World) ([]byte, error) {
	if world == nil {
		return nil, errors.New("world cannot be nil")
	}

	pkg := model.QingzhouWorldPackage{
		Spec:        "qingzhou_world",
		SpecVersion: "1.0",
		Data: model.WorldPackageData{
			Title:           world.Title,
			Model:           world.Model,
			Description:     world.Description,
			Worldview:       world.Worldview,
			Tags:            world.Tags,
			CoverImage:      world.CoverImage,
			CurrentLocation: world.CurrentLocation,
			Locations:       world.Locations,
			NPCs:            world.NPCs,
			Characters:      world.Characters,
			Player:          world.Player,
			ExportMeta: &model.WorldExportMeta{
				Format:     "qingzhou_world_package",
				Version:    "1.0",
				Engine:     "qingzhou-rpg-v1",
				ExportedAt: time.Now(),
				Author:     "Qingzhou Adventurer",
				Notes:      "Exported using Qingzhou RPG Engine - QWP-1.0 Open World Specification",
			},
		},
	}

	return json.MarshalIndent(pkg, "", "  ")
}

// ExportCharacterTavernV2JSON serializes a Character into standard TavernCard V2 JSON
func ExportCharacterTavernV2JSON(char *model.Character) ([]byte, error) {
	if char == nil {
		return nil, errors.New("character cannot be nil")
	}

	ext := make(map[string]interface{})
	if char.Metrics != nil {
		ext["qingzhou_metrics"] = char.Metrics
	}
	if char.Location != "" {
		ext["qingzhou_location"] = char.Location
	}

	v2 := model.TavernCardV2{
		Spec:        "chara_card_v2",
		SpecVersion: "2.0",
		Data: model.TavernCardV2Data{
			Name:                   char.Name,
			Description:            char.Description,
			Personality:            char.Personality,
			Scenario:               char.Scenario,
			FirstMes:               char.FirstMes,
			MesExample:             char.MesExample,
			CreatorNotes:           char.CreatorNotes,
			SystemPrompt:           char.SystemPrompt,
			PostHistoryInstruction: char.PostHistoryInstruction,
			Tags:                   char.Tags,
			AlternateGreetings:     char.AlternateGreetings,
			Extensions:             ext,
		},
	}

	return json.MarshalIndent(v2, "", "  ")
}

// EmbedMetadataIntoPNG inserts a tEXt chunk with the given keyword and text payload into a valid PNG byte stream
func EmbedMetadataIntoPNG(pngBytes []byte, keyword string, payload []byte) ([]byte, error) {
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if len(pngBytes) < 8 || !bytes.Equal(pngBytes[:8], pngHeader) {
		return nil, errors.New("input data is not a valid PNG image")
	}

	// Prepare tEXt chunk data: keyword + "\0" + base64(payload)
	b64Payload := base64.StdEncoding.EncodeToString(payload)
	chunkData := append([]byte(keyword), 0)
	chunkData = append(chunkData, []byte(b64Payload)...)

	// Build chunk: [4 bytes length][4 bytes "tEXt"][chunkData][4 bytes CRC32]
	var chunkBuf bytes.Buffer
	chunkLen := uint32(len(chunkData))
	_ = binary.Write(&chunkBuf, binary.BigEndian, chunkLen)
	chunkBuf.WriteString("tEXt")
	chunkBuf.Write(chunkData)

	crc := crc32.NewIEEE()
	crc.Write([]byte("tEXt"))
	crc.Write(chunkData)
	crcVal := crc.Sum32()
	_ = binary.Write(&chunkBuf, binary.BigEndian, crcVal)

	newChunk := chunkBuf.Bytes()

	// Locate IEND chunk in the original PNG
	reader := bytes.NewReader(pngBytes)
	_, _ = reader.Seek(8, io.SeekStart)

	iendPos := -1
	for {
		currPos, _ := reader.Seek(0, io.SeekCurrent)
		var length uint32
		if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
			break
		}

		chunkType := make([]byte, 4)
		if _, err := io.ReadFull(reader, chunkType); err != nil {
			break
		}

		if string(chunkType) == "IEND" {
			iendPos = int(currPos)
			break
		}

		// Skip chunk data + 4 bytes CRC
		if _, err := reader.Seek(int64(length)+4, io.SeekCurrent); err != nil {
			break
		}
	}

	if iendPos == -1 {
		return nil, errors.New("corrupt PNG: IEND chunk not found")
	}

	// Splice the new tEXt chunk right before IEND
	var result bytes.Buffer
	result.Write(pngBytes[:iendPos])
	result.Write(newChunk)
	result.Write(pngBytes[iendPos:])

	return result.Bytes(), nil
}

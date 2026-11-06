package cardparser

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"qingzhou/server/internal/model"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ParseCard parses either a PNG file (with tEXt/iTXt chunk) or a JSON file
func ParseCard(data []byte, fileName string) (*model.Character, error) {
	// Check if data is PNG
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if len(data) >= 8 && bytes.Equal(data[:8], pngHeader) {
		return parsePNG(data)
	}

	// Try parsing directly as JSON
	return parseJSON(data)
}

// ParseWorldPackage parses either a PNG with embedded qingzhou_world chunk or a QWP-1.0 JSON file
func ParseWorldPackage(data []byte) (*model.QingzhouWorldPackage, error) {
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	if len(data) >= 8 && bytes.Equal(data[:8], pngHeader) {
		return parseWorldPNG(data)
	}
	return parseWorldJSON(data)
}

func parseWorldPNG(data []byte) (*model.QingzhouWorldPackage, error) {
	reader := bytes.NewReader(data)
	header := make([]byte, 8)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}

	for {
		var length uint32
		if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}

		chunkType := make([]byte, 4)
		if _, err := io.ReadFull(reader, chunkType); err != nil {
			return nil, err
		}

		chunkData := make([]byte, length)
		if _, err := io.ReadFull(reader, chunkData); err != nil {
			return nil, err
		}

		var crc uint32
		if err := binary.Read(reader, binary.BigEndian, &crc); err != nil {
			return nil, err
		}

		chunkName := string(chunkType)
		if chunkName == "tEXt" {
			nullIdx := bytes.IndexByte(chunkData, 0)
			if nullIdx != -1 {
				keyword := string(chunkData[:nullIdx])
				text := string(chunkData[nullIdx+1:])
				if keyword == "qingzhou_world" || keyword == "world" {
					decoded, err := base64.StdEncoding.DecodeString(text)
					if err == nil {
						return parseWorldJSON(decoded)
					}
					return parseWorldJSON([]byte(text))
				}
			}
		} else if chunkName == "iTXt" {
			parts := bytes.SplitN(chunkData, []byte{0}, 4)
			if len(parts) >= 4 {
				keyword := string(parts[0])
				if keyword == "qingzhou_world" || keyword == "world" {
					rest := parts[3]
					compFlag := parts[1]
					if len(compFlag) > 0 && compFlag[0] == 1 {
						zReader, err := zlib.NewReader(bytes.NewReader(rest))
						if err == nil {
							decompressed, _ := io.ReadAll(zReader)
							_ = zReader.Close()
							rest = decompressed
						}
					}
					decoded, err := base64.StdEncoding.DecodeString(string(rest))
					if err == nil {
						return parseWorldJSON(decoded)
					}
					return parseWorldJSON(rest)
				}
			}
		} else if chunkName == "IEND" {
			break
		}
	}

	return nil, errors.New("no qingzhou_world metadata found in PNG")
}

func parseWorldJSON(data []byte) (*model.QingzhouWorldPackage, error) {
	// 1. Strict QWP-1.0 container format
	var pkg model.QingzhouWorldPackage
	if err := json.Unmarshal(data, &pkg); err == nil && pkg.Spec == "qingzhou_world" && pkg.Data.Title != "" {
		return &pkg, nil
	}

	// 2. Direct WorldPackageData format
	var wpData model.WorldPackageData
	if err := json.Unmarshal(data, &wpData); err == nil && wpData.Title != "" && len(wpData.Locations) > 0 {
		return &model.QingzhouWorldPackage{
			Spec:        "qingzhou_world",
			SpecVersion: "1.0",
			Data:        wpData,
		}, nil
	}

	// 3. Direct model.World format
	var w model.World
	if err := json.Unmarshal(data, &w); err == nil && w.Title != "" && len(w.Locations) > 0 {
		return &model.QingzhouWorldPackage{
			Spec:        "qingzhou_world",
			SpecVersion: "1.0",
			Data: model.WorldPackageData{
				Title:           w.Title,
				Description:     w.Description,
				Worldview:       w.Worldview,
				Tags:            w.Tags,
				CoverImage:      w.CoverImage,
				CurrentLocation: w.CurrentLocation,
				Locations:       w.Locations,
				NPCs:            w.NPCs,
				Characters:      w.Characters,
				Player:          w.Player,
			},
		}, nil
	}

	return nil, errors.New("data is not a valid Qingzhou World Package (QWP)")
}

func parsePNG(data []byte) (*model.Character, error) {
	reader := bytes.NewReader(data)
	// Skip header
	header := make([]byte, 8)
	if _, err := io.ReadFull(reader, header); err != nil {
		return nil, err
	}

	for {
		var length uint32
		if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}

		chunkType := make([]byte, 4)
		if _, err := io.ReadFull(reader, chunkType); err != nil {
			return nil, err
		}

		chunkData := make([]byte, length)
		if _, err := io.ReadFull(reader, chunkData); err != nil {
			return nil, err
		}

		// Skip 4-byte CRC
		var crc uint32
		if err := binary.Read(reader, binary.BigEndian, &crc); err != nil {
			return nil, err
		}

		chunkName := string(chunkType)
		if chunkName == "tEXt" {
			nullIdx := bytes.IndexByte(chunkData, 0)
			if nullIdx != -1 {
				keyword := string(chunkData[:nullIdx])
				text := string(chunkData[nullIdx+1:])
				if keyword == "chara" || keyword == "ccv3" {
					decoded, err := base64.StdEncoding.DecodeString(text)
					if err == nil {
						return parseJSON(decoded)
					}
					// Some formats may not be base64-encoded, try raw json
					return parseJSON([]byte(text))
				}
			}
		} else if chunkName == "iTXt" {
			// iTXt format: keyword \0 comp_flag comp_method lang \0 trans_kw \0 text
			parts := bytes.SplitN(chunkData, []byte{0}, 4)
			if len(parts) >= 4 {
				keyword := string(parts[0])
				if keyword == "chara" || keyword == "ccv3" {
					rest := parts[3]
					// check comp_flag
					compFlag := parts[1]
					if len(compFlag) > 0 && compFlag[0] == 1 {
						// Compressed
						zReader, err := zlib.NewReader(bytes.NewReader(rest))
						if err == nil {
							decompressed, err := io.ReadAll(zReader)
							_ = zReader.Close()
							if err == nil {
								rest = decompressed
							}
						}
					}
					decoded, err := base64.StdEncoding.DecodeString(string(rest))
					if err == nil {
						return parseJSON(decoded)
					}
					return parseJSON(rest)
				}
			}
		} else if chunkName == "IEND" {
			break
		}
	}

	return nil, errors.New("no character card metadata found in PNG (keyword 'chara' or 'ccv3' missing)")
}

func parseJSON(data []byte) (*model.Character, error) {
	// First attempt TavernCard V2 format
	var v2 model.TavernCardV2
	if err := json.Unmarshal(data, &v2); err == nil && v2.Data.Name != "" {
		return convertV2ToModel(&v2), nil
	}

	// Try flat V1 format or direct json
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Check if "data" key exists even if spec wasn't strictly chara_card_v2
	if subData, ok := raw["data"].(map[string]interface{}); ok {
		raw = subData
	}

	name := getString(raw, "name")
	scenarioTitle := getString(raw, "scenario_title")
	if scenarioTitle == "" {
		scenarioTitle = getString(raw, "title")
	}
	if scenarioTitle == "" && name != "" {
		scenarioTitle = fmt.Sprintf("《%s 的奇遇世界》", name)
	}

	char := &model.Character{
		ID:                     uuid.New().String(),
		Name:                   name,
		ScenarioTitle:          scenarioTitle,
		Description:            getString(raw, "description"),
		Personality:            getString(raw, "personality"),
		Scenario:               getString(raw, "scenario"),
		FirstMes:               getString(raw, "first_mes"),
		MesExample:             getString(raw, "mes_example"),
		SystemPrompt:           getString(raw, "system_prompt"),
		PostHistoryInstruction: getString(raw, "post_history_instructions"),
		CreatorNotes:           getString(raw, "creator_notes"),
		Tags:                   getStringSlice(raw, "tags"),
		AlternateGreetings:     getStringSlice(raw, "alternate_greetings"),
		EmotionMap:             make(map[string]string),
		CreatedAt:              time.Now(),
	}

	if char.Name == "" {
		return nil, errors.New("character name cannot be empty")
	}

	return char, nil
}

func convertV2ToModel(v2 *model.TavernCardV2) *model.Character {
	d := v2.Data
	scenarioTitle := fmt.Sprintf("《%s 的奇遇世界》", d.Name)
	return &model.Character{
		ID:                     uuid.New().String(),
		Name:                   d.Name,
		ScenarioTitle:          scenarioTitle,
		Description:            d.Description,
		Personality:            d.Personality,
		Scenario:               d.Scenario,
		FirstMes:               d.FirstMes,
		MesExample:             d.MesExample,
		SystemPrompt:           d.SystemPrompt,
		PostHistoryInstruction: d.PostHistoryInstruction,
		CreatorNotes:           d.CreatorNotes,
		Tags:                   d.Tags,
		AlternateGreetings:     d.AlternateGreetings,
		EmotionMap:             make(map[string]string),
		CreatedAt:              time.Now(),
	}
}

func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if s, ok := val.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if val, ok := m[key]; ok {
		if arr, ok := val.([]interface{}); ok {
			result := make([]string, 0, len(arr))
			for _, item := range arr {
				if s, ok := item.(string); ok {
					result = append(result, strings.TrimSpace(s))
				}
			}
			return result
		}
	}
	return nil
}

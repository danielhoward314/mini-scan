package scanning

import (
	"encoding/json"
	"fmt"
)

const (
	Version = iota
	V1
	V2
)

type Scan struct {
	Ip          string      `json:"ip"`
	Port        uint32      `json:"port"`
	Service     string      `json:"service"`
	Timestamp   int64       `json:"timestamp"`
	DataVersion int         `json:"data_version"`
	Data        interface{} `json:"data"`
}

type V1Data struct {
	ResponseBytesUtf8 []byte `json:"response_bytes_utf8"`
}

type V2Data struct {
	ResponseStr string `json:"response_str"`
}

func (s *Scan) NormalizeResponse() (string, error) {
	switch s.DataVersion {
	case V1:
		dataBytes, err := json.Marshal(s.Data)
		if err != nil {
			return "", fmt.Errorf("marshal v1 data: %w", err)
		}
		var v1 V1Data
		if err := json.Unmarshal(dataBytes, &v1); err != nil {
			return "", fmt.Errorf("unmarshal v1 data: %w", err)
		}

		return string(v1.ResponseBytesUtf8), nil

	case V2:
		dataBytes, err := json.Marshal(s.Data)
		if err != nil {
			return "", fmt.Errorf("marshal v2 data: %w", err)
		}
		var v2 V2Data
		if err := json.Unmarshal(dataBytes, &v2); err != nil {
			return "", fmt.Errorf("unmarshal v2 data: %w", err)
		}

		return v2.ResponseStr, nil

	default:
		return "", fmt.Errorf("unknown data version: %d", s.DataVersion)
	}
}

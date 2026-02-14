package apijson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var (
	ErrNoBodyToRead              = errors.New("no body to read")
	ErrFailedToParseJSON         = errors.New("failed to parse JSON")
	ErrFailedToUnmarshalData     = errors.New("failed to unmarshal data")
	ErrFailedToUnmarshalMetadata = errors.New("failed to unmarshal metadata")
)

type Response[T any] struct {
	Data     T
	Metadata map[string]any
}

func DecodeJSONResponse[T any](body io.Reader, res T) (T, map[string]any, error) {
	if body == nil {
		return res, nil, ErrNoBodyToRead
	}

	decoded := make(map[string]json.RawMessage)
	if err := json.NewDecoder(body).Decode(&decoded); err != nil {
		return res, nil, fmt.Errorf("%w: %w", ErrFailedToParseJSON, err)
	}

	metadata := make(map[string]any)
	for key, raw := range decoded {
		if key == "data" {
			if err := json.Unmarshal(raw, &res); err != nil {
				return res, nil, fmt.Errorf("%w: %w", ErrFailedToUnmarshalData, err)
			}
			continue
		}

		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			return res, nil, fmt.Errorf("%w: %w", ErrFailedToUnmarshalMetadata, err)
		}
		metadata[key] = value
	}

	return res, metadata, nil
}

func DecodeJSONBytes[T any](payload []byte) (*T, error) {
	var target T
	result, _, err := DecodeJSONResponse(bytes.NewReader(payload), target)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &result, nil
}

package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
)

type rawCase struct {
	Kind Kind `json:"kind"`
}

func Parse(data []byte) (Case, error) {
	var raw rawCase
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&raw); err != nil {
		return nil, Invalidf("invalid JSON: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, Invalidf("invalid JSON: trailing data after the case object")
	}
	switch raw.Kind {
	case KindSlit:
		var s Slit
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, Invalidf("invalid slit JSON: %v", err)
		}
		if err := s.Validate(); err != nil {
			return nil, err
		}
		return &s, nil
	case KindAperture:
		var a Aperture
		if err := json.Unmarshal(data, &a); err != nil {
			return nil, Invalidf("invalid aperture JSON: %v", err)
		}
		if err := a.Validate(); err != nil {
			return nil, err
		}
		return &a, nil
	default:
		return nil, Invalidf("unknown kind %q: must be \"slit\" or \"aperture\"",
			string(raw.Kind))
	}
}

func ReadFrom(r io.Reader) (Case, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, Invalidf("read input: %v", err)
	}
	return Parse(data)
}

func LoadFile(path string) (Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, Invalidf("file %q does not exist", path)
		}
		return nil, Invalidf("read file %q: %v", path, err)
	}
	return Parse(data)
}

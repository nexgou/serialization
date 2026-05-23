// Package serialization provides JSON and XML encoding/decoding for Nexgou applications.
//
// Usage:
//
//	data, err := svc.EncodeJSON(myStruct)
//	err = svc.DecodeJSON(data, &target)
//
//	xmlBytes, err := svc.EncodeXML(myStruct)
package serialization

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"

	"github.com/nexgou/server/src/logger"
)

// Format selects the serialization format.
type Format string

const (
	FormatJSON Format = "json"
	FormatXML  Format = "xml"
)

// SerializationService provides JSON and XML encode/decode helpers.
type SerializationService struct {
	log *logger.ScopedLogger
}

// NewSerializationService creates a new SerializationService.
// Depends on *logger.LoggerService.
func NewSerializationService(log *logger.LoggerService) *SerializationService {
	return &SerializationService{log: log.WithContext("SerializationService")}
}

// EncodeJSON encodes v to a JSON byte slice.
// Use EncodeJSONPretty for human-readable output.
func (s *SerializationService) EncodeJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}

// EncodeJSONPretty encodes v to an indented JSON byte slice.
func (s *SerializationService) EncodeJSONPretty(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

// DecodeJSON decodes a JSON byte slice into target.
func (s *SerializationService) DecodeJSON(data []byte, target any) error {
	return json.Unmarshal(data, target)
}

// EncodeXML encodes v to an XML byte slice.
func (s *SerializationService) EncodeXML(v any) ([]byte, error) {
	return xml.Marshal(v)
}

// EncodeXMLPretty encodes v to an indented XML byte slice with XML header.
func (s *SerializationService) EncodeXMLPretty(v any) ([]byte, error) {
	buf := &bytes.Buffer{}
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(buf)
	enc.Indent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DecodeXML decodes an XML byte slice into target.
func (s *SerializationService) DecodeXML(data []byte, target any) error {
	return xml.Unmarshal(data, target)
}

// Encode serializes v in the specified format.
func (s *SerializationService) Encode(format Format, v any) ([]byte, error) {
	switch format {
	case FormatJSON:
		return s.EncodeJSON(v)
	case FormatXML:
		return s.EncodeXML(v)
	default:
		return nil, fmt.Errorf("nexgou/serialization: unsupported format: %s", format)
	}
}

// Decode deserializes data in the specified format into target.
func (s *SerializationService) Decode(format Format, data []byte, target any) error {
	switch format {
	case FormatJSON:
		return s.DecodeJSON(data, target)
	case FormatXML:
		return s.DecodeXML(data, target)
	default:
		return fmt.Errorf("nexgou/serialization: unsupported format: %s", format)
	}
}

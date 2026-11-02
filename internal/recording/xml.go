package recording

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// safeTokens enforces a depth limit and rejects DTDs in the same decoding pass.
type safeTokens struct {
	decoder *xml.Decoder
	depth   int
	points  int
}

func (tokens *safeTokens) Token() (xml.Token, error) {
	token, err := tokens.decoder.Token()
	if err != nil {
		return nil, err
	}

	switch value := token.(type) {
	case xml.StartElement:
		tokens.depth++

		if value.Name.Local == "trkpt" || value.Name.Local == "rtept" || value.Name.Local == "Trackpoint" {
			tokens.points++
			if tokens.points > MaxSamples {
				return nil, Invalid("too many samples")
			}
		}

		if tokens.depth > 64 {
			return nil, Invalid("XML nesting exceeds limit")
		}
	case xml.EndElement:
		tokens.depth--
	case xml.Directive:
		return nil, Invalid("XML directives are unsupported")
	default:
	}

	return token, nil
}

// DecodeXML validates one bounded XML document without a second decoding pass.
func DecodeXML(reader io.Reader, target any) error {
	decoder := xml.NewTokenDecoder(&safeTokens{decoder: xml.NewDecoder(reader)})
	if err := decoder.Decode(target); err != nil {
		return Invalid("cannot decode XML: " + err.Error())
	}

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return Invalid("truncated XML")
		}

		switch value := token.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(value)) != "" {
				return Invalid("content after XML document")
			}
		case xml.Comment, xml.ProcInst:
		default:
			return Invalid("multiple XML documents")
		}
	}
}

package transport

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// XHTTPRange retains an authored int32 integer or range string. Its zero
// value is integer 0; optional presence belongs to the enclosing pointer.
type XHTTPRange struct {
	number   int32
	text     string
	isString bool
}

// XHTTPRangeNumber constructs an integer scalar.
func XHTTPRangeNumber(value int32) XHTTPRange { return XHTTPRange{number: value} }

// XHTTPRangeText retains text for field validation, without normalizing it.
func XHTTPRangeText(value string) XHTTPRange { return XHTTPRange{text: value, isString: true} }

// Value returns the authored JSON scalar type and value.
func (r XHTTPRange) Value() any {
	if r.isString {
		return r.text
	}
	return r.number
}

func (r XHTTPRange) MarshalJSON() ([]byte, error) { return json.Marshal(r.Value()) }

func (r *XHTTPRange) UnmarshalJSON(data []byte) error {
	var text string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		if _, _, err := parseXHTTPRange(text); errors.Is(err, errXHTTPRangeOverflow) {
			return err
		}
		*r = XHTTPRangeText(text)
		return nil
	}
	var number int32
	if string(data) == "null" || json.Unmarshal(data, &number) != nil {
		return errors.New("xhttp range requires an int32 integer or string")
	}
	*r = XHTTPRangeNumber(number)
	return nil
}

var (
	errXHTTPRangeSyntax   = errors.New("xhttp range text is invalid")
	errXHTTPRangeOverflow = errors.New("xhttp range endpoint exceeds int32")
)

// bounds orders endpoints only for validation. It never changes the scalar.
func (r XHTTPRange) bounds() (int32, int32, error) {
	if !r.isString {
		return r.number, r.number, nil
	}
	left, right, err := parseXHTTPRange(r.text)
	if left > right {
		left, right = right, left
	}
	return left, right, err
}

func parseXHTTPRange(text string) (int32, int32, error) {
	if text == "" {
		return 0, 0, nil
	}
	left, err := parseXHTTPInt32(text)
	if err == nil || errors.Is(err, errXHTTPRangeOverflow) {
		return left, left, err
	}
	// The first dash may be a sign. The next dash separates the endpoints.
	start := 0
	if text[0] == '-' {
		start = 1
	}
	separator := strings.IndexByte(text[start:], '-')
	if separator < 0 {
		return 0, 0, errXHTTPRangeSyntax
	}
	separator += start
	left, leftErr := parseXHTTPInt32(text[:separator])
	right, rightErr := parseXHTTPInt32(text[separator+1:])
	if errors.Is(leftErr, errXHTTPRangeOverflow) || errors.Is(rightErr, errXHTTPRangeOverflow) {
		return 0, 0, errXHTTPRangeOverflow
	}
	if leftErr != nil || rightErr != nil {
		return 0, 0, errXHTTPRangeSyntax
	}
	return left, right, nil
}

func parseXHTTPInt32(text string) (int32, error) {
	number, err := strconv.ParseInt(text, 10, 32)
	if errors.Is(err, strconv.ErrRange) {
		return 0, errXHTTPRangeOverflow
	}
	if err != nil {
		return 0, errXHTTPRangeSyntax
	}
	return int32(number), nil
}

package httpx

import (
	"errors"
	"strconv"
	"strings"
)

var ErrRangeNotSatisfiable = errors.New("range not satisfiable")

type ByteRange struct {
	Start   int64
	End     int64
	Partial bool
}

func ParseSingleRange(rangeHeader string, size int64) (ByteRange, error) {
	if rangeHeader == "" {
		return ByteRange{Start: 0, End: size - 1, Partial: false}, nil
	}
	if !strings.HasPrefix(rangeHeader, "bytes=") {
		return ByteRange{}, ErrRangeNotSatisfiable
	}
	spec := strings.TrimPrefix(rangeHeader, "bytes=")

	if strings.Contains(spec, ",") {
		return ByteRange{}, ErrRangeNotSatisfiable
	}

	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return ByteRange{}, ErrRangeNotSatisfiable
	}

	startStr := strings.TrimSpace(parts[0])
	endStr := strings.TrimSpace(parts[1])

	if startStr == "" {
		return ByteRange{}, ErrRangeNotSatisfiable
	}

	start, err := strconv.ParseInt(startStr, 10, 64)
	if err != nil || start < 0 {
		return ByteRange{}, ErrRangeNotSatisfiable
	}

	var end int64
	if endStr == "" {
		end = size - 1
	} else {
		end, err = strconv.ParseInt(endStr, 10, 64)
		if err != nil || end < 0 {
			return ByteRange{}, ErrRangeNotSatisfiable
		}
	}

	if size <= 0 || start >= size {
		return ByteRange{}, ErrRangeNotSatisfiable
	}
	if end >= size {
		end = size - 1
	}
	if end < start {
		return ByteRange{}, ErrRangeNotSatisfiable
	}

	return ByteRange{Start: start, End: end, Partial: true}, nil
}

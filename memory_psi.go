package sentinel

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

func parsePSI(reader io.Reader) (MemorySample, error) {
	scanner := bufio.NewScanner(reader)
	var some, full *float64
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || (fields[0] != "some" && fields[0] != "full") {
			continue
		}
		var slot **float64
		if fields[0] == "some" {
			slot = &some
		} else {
			slot = &full
		}
		if *slot != nil {
			return MemorySample{}, fmt.Errorf("invalid PSI data: duplicate %s record", fields[0])
		}
		var value *float64
		for _, field := range fields[1:] {
			key, raw, ok := strings.Cut(field, "=")
			if !ok || key != "avg10" {
				continue
			}
			parsed, err := strconv.ParseFloat(raw, 64)
			if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 || parsed > 100 {
				return MemorySample{}, fmt.Errorf("invalid PSI %s avg10 value %q", fields[0], raw)
			}
			value = &parsed
			break
		}
		if value == nil {
			return MemorySample{}, fmt.Errorf("invalid PSI data: missing %s avg10", fields[0])
		}
		*slot = value
	}
	if err := scanner.Err(); err != nil {
		return MemorySample{}, err
	}
	if some == nil || full == nil {
		return MemorySample{}, fmt.Errorf("invalid PSI data: missing some or full record")
	}
	return MemorySample{Platform: MemoryLinuxPSI, SomeAvg10Percent: *some, FullAvg10Percent: *full}, nil
}

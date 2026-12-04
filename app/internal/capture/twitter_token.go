package capture

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The syndication endpoint wants a token computed from the tweet's id,
// the way the widget's JavaScript does:
//
//	((Number(id) / 1e15) * Math.PI).toString(36).replace(/(0+|\.)/g, '')
//
// The hard part is Number.prototype.toString(36), which writes the
// shortest base-36 string that reads back as the same double.
// jsFormatRadix36 follows V8's DoubleToRadixCString, so the token is the
// browser's, character for character.

func syndicationToken(id string) string {
	n, err := strconv.ParseFloat(id, 64)
	if err != nil {
		return ""
	}
	return tokenStripRe.ReplaceAllString(jsFormatRadix36(n/1e15*math.Pi), "")
}

var tokenStripRe = regexp.MustCompile(`(0+|\.)`)

const radix36Digits = "0123456789abcdefghijklmnopqrstuvwxyz"

func jsFormatRadix36(v float64) string {
	integer := math.Floor(v)
	fraction := v - integer

	// delta is half the gap to the next double: once what is left of the
	// fraction is smaller, no further digit changes which double the
	// string reads back as.
	delta := 0.5 * (math.Nextafter(v, math.Inf(1)) - v)
	if smallest := math.Nextafter(0, 1); delta < smallest {
		delta = smallest
	}

	var frac []byte
	if fraction >= delta {
		for {
			fraction *= 36
			delta *= 36
			digit := int(fraction)
			frac = append(frac, radix36Digits[digit])
			fraction -= float64(digit)
			// Round the last digit up when the remainder says so (ties to
			// even), carrying to the left; a carry off the front goes to
			// the integer part.
			if fraction > 0.5 || (fraction == 0.5 && digit%2 == 1) {
				if fraction+delta > 1 {
					i := len(frac) - 1
					for {
						if i < 0 {
							integer++
							frac = frac[:0]
							break
						}
						d := strings.IndexByte(radix36Digits, frac[i])
						if d+1 < 36 {
							frac[i] = radix36Digits[d+1]
							frac = frac[:i+1]
							break
						}
						i--
					}
					break
				}
			}
			if fraction < delta {
				break
			}
		}
	}

	var whole []byte
	if integer <= 0 {
		whole = []byte{'0'}
	} else {
		for integer > 0 {
			rem := math.Mod(integer, 36)
			whole = append([]byte{radix36Digits[int(rem)]}, whole...)
			integer = (integer - rem) / 36
		}
	}
	if len(frac) == 0 {
		return string(whole)
	}
	return string(whole) + "." + string(frac)
}

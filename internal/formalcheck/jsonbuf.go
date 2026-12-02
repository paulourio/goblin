package formalcheck

import (
	"math"
	"math/bits"
	"slices"
	"strconv"
)

// AppendRat appends `{"num":"<num>","den":"<den>"}` to buf.
func AppendRat(buf []byte, num, den string) []byte {
	buf = append(buf, `{"num":"`...)
	buf = append(buf, num...)
	buf = append(buf, `","den":"`...)
	buf = append(buf, den...)
	buf = append(buf, `"}`...)
	return buf
}

// AppendFloat64Bits appends the decimal uint64 IEEE-754 bit pattern of v.
func AppendFloat64Bits(buf []byte, v float64) []byte {
	return strconv.AppendUint(buf, math.Float64bits(v), 10)
}

// AppendInt appends a decimal int.
func AppendInt(buf []byte, v int) []byte {
	return strconv.AppendInt(buf, int64(v), 10)
}

// AppendInt64 appends a decimal int64.
func AppendInt64(buf []byte, v int64) []byte {
	return strconv.AppendInt(buf, v, 10)
}

// AppendBool appends `true` or `false`.
func AppendBool(buf []byte, v bool) []byte {
	return strconv.AppendBool(buf, v)
}

// FormatDyadicLimbsRat formats the exact dyadic rational (-1)^neg * (sum_k limbs[k]*2^(64*k)) * 2^exp
// as reduced decimal numerator and denominator strings without importing math/big.
func FormatDyadicLimbsRat(limbs []uint64, exp int, neg bool) (numStr, denStr string) {
	hi := len(limbs) - 1
	for hi >= 0 && limbs[hi] == 0 {
		hi--
	}
	if hi < 0 {
		return "0", "1"
	}

	// Copy significant limbs so we can shift in place.
	mag := slices.Clone(limbs[:hi+1])

	lo := 0
	for mag[lo] == 0 {
		lo++
	}
	tz := lo*64 + bits.TrailingZeros64(mag[lo])

	if exp >= 0 {
		mag = shlLimbs(mag, uint(exp))
		return formatSignedLimbsDec(mag, neg), "1"
	}

	shift := -exp
	if tz >= shift {
		mag = shrLimbs(mag, uint(shift))
		return formatSignedLimbsDec(mag, neg), "1"
	}
	if tz > 0 {
		mag = shrLimbs(mag, uint(tz))
		shift -= tz
	}
	denLimbs := shlLimbs([]uint64{1}, uint(shift))
	return formatSignedLimbsDec(mag, neg), formatSignedLimbsDec(denLimbs, false)
}

func shlLimbs(src []uint64, shift uint) []uint64 {
	if shift == 0 {
		return src
	}
	wordShift := int(shift / 64)
	bitShift := shift % 64
	out := make([]uint64, len(src)+wordShift+1)
	if bitShift == 0 {
		copy(out[wordShift:], src)
	} else {
		var carry uint64
		for i, w := range src {
			out[i+wordShift] = (w << bitShift) | carry
			carry = w >> (64 - bitShift)
		}
		out[len(src)+wordShift] = carry
	}
	for len(out) > 1 && out[len(out)-1] == 0 {
		out = out[:len(out)-1]
	}
	return out
}

func shrLimbs(src []uint64, shift uint) []uint64 {
	if shift == 0 {
		return src
	}
	wordShift := int(shift / 64)
	bitShift := shift % 64
	if wordShift >= len(src) {
		return []uint64{0}
	}
	n := len(src) - wordShift
	out := make([]uint64, n)
	if bitShift == 0 {
		copy(out, src[wordShift:])
	} else {
		for i := range n {
			w := src[i+wordShift] >> bitShift
			if i+wordShift+1 < len(src) {
				w |= src[i+wordShift+1] << (64 - bitShift)
			}
			out[i] = w
		}
	}
	for len(out) > 1 && out[len(out)-1] == 0 {
		out = out[:len(out)-1]
	}
	return out
}

func formatSignedLimbsDec(mag []uint64, neg bool) string {
	const base = uint64(1_000_000_000) // 10^9 fits in 30 bits; Div64 never overflows with rem < base.
	work := slices.Clone(mag)
	for len(work) > 0 && work[len(work)-1] == 0 {
		work = work[:len(work)-1]
	}
	if len(work) == 0 {
		return "0"
	}
	var chunks []uint64
	for len(work) > 0 {
		var rem uint64
		for i := len(work) - 1; i >= 0; i-- {
			var q uint64
			q, rem = bits.Div64(rem, work[i], base)
			work[i] = q
		}
		chunks = append(chunks, rem)
		for len(work) > 0 && work[len(work)-1] == 0 {
			work = work[:len(work)-1]
		}
	}
	buf := make([]byte, 0, len(chunks)*9+1)
	if neg {
		buf = append(buf, '-')
	}
	buf = strconv.AppendUint(buf, chunks[len(chunks)-1], 10)
	for i := len(chunks) - 2; i >= 0; i-- {
		var tmp [9]byte
		v := chunks[i]
		for d := 8; d >= 0; d-- {
			tmp[d] = byte('0' + v%10)
			v /= 10
		}
		buf = append(buf, tmp[:]...)
	}
	return string(buf)
}

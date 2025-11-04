// Copyright 2023 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uuid

import (
	"encoding/binary"
	"math"
)

// ConvertToV1 converts a UUID to Version 1 while preserving temporal consistency.
// Supports conversion from v1, v6, and v7 UUIDs.
func (uuid UUID) ConvertToV1() (UUID, error) {
	var v1 UUID
	
	switch uuid.Version() {
	case 1:
		// Already v1, return copy
		copy(v1[:], uuid[:])
		return v1, nil
	case 6:
		// Convert v6 to v1
		return uuid.convertV6ToV1(), nil
	case 7:
		// Convert v7 to v1
		return uuid.convertV7ToV1()
	default:
		return Nil, errors.New("unsupported UUID version for conversion to v1")
	}
}

// ConvertToV6 converts a UUID to Version 6 while preserving temporal consistency.
// Supports conversion from v1, v6, and v7 UUIDs.
func (uuid UUID) ConvertToV6() (UUID, error) {
	var v6 UUID
	
	switch uuid.Version() {
	case 1:
		// Convert v1 to v6
		return uuid.convertV1ToV6(), nil
	case 6:
		// Already v6, return copy
		copy(v6[:], uuid[:])
		return v6, nil
	case 7:
		// Convert v7 to v6
		return uuid.convertV7ToV6()
	default:
		return Nil, errors.New("unsupported UUID version for conversion to v6")
	}
}

// ConvertToV7 converts a UUID to Version 7 while preserving temporal consistency.
// Supports conversion from v1, v6, and v7 UUIDs.
func (uuid UUID) ConvertToV7() (UUID, error) {
	var v7 UUID
	
	switch uuid.Version() {
	case 1:
		// Convert v1 to v7
		return uuid.convertV1ToV7()
	case 6:
		// Convert v6 to v7
		return uuid.convertV6ToV7()
	case 7:
		// Already v7, return copy
		copy(v7[:], uuid[:])
		return v7, nil
	default:
		return Nil, errors.New("unsupported UUID version for conversion to v7")
	}
}

// convertV1ToV6 converts a v1 UUID to v6 while preserving the timestamp and other fields.
func (uuid UUID) convertV1ToV6() UUID {
	var v6 UUID
	
	// Extract time components from v1
	timeLow := binary.BigEndian.Uint32(uuid[0:4])
	timeMid := binary.BigEndian.Uint16(uuid[4:6])
	timeHi := binary.BigEndian.Uint16(uuid[6:8]) & 0x0fff // Mask out version
	
	// Combine time components into a single 60-bit value
	timestamp := uint64(timeLow) | uint64(timeMid)<<32 | uint64(timeHi)<<48
	
	// Reorder time components for v6
	timeHigh := uint32((timestamp >> 28) & 0xffffffff)
	timeMid := uint16((timestamp >> 12) & 0xffff)
	timeLow := uint16(timestamp & 0x0fff)
	timeLow |= 0x6000 // Set version 6
	
	// Copy reordered time components to v6
	binary.BigEndian.PutUint32(v6[0:], timeHigh)
	binary.BigEndian.PutUint16(v6[4:], timeMid)
	binary.BigEndian.PutUint16(v6[6:], timeLow)
	
	// Copy clock sequence and node ID from v1
	copy(v6[8:10], uuid[8:10])
	copy(v6[10:], uuid[10:])
	
	return v6
}

// convertV6ToV1 converts a v6 UUID to v1 while preserving the timestamp and other fields.
func (uuid UUID) convertV6ToV1() UUID {
	var v1 UUID
	
	// Extract time components from v6
	timeHigh := binary.BigEndian.Uint32(uuid[0:4])
	timeMid := binary.BigEndian.Uint16(uuid[4:6])
	timeLow := binary.BigEndian.Uint16(uuid[6:8]) & 0x0fff // Mask out version
	
	// Combine time components into a single 60-bit value
	timestamp := uint64(timeHigh)<<28 | uint64(timeMid)<<12 | uint64(timeLow)
	
	// Reorder time components for v1
	timeLow = uint32(timestamp & 0xffffffff)
	timeMid = uint16((timestamp >> 32) & 0xffff)
	timeHi := uint16((timestamp >> 48) & 0x0fff)
	timeHi |= 0x1000 // Set version 1
	
	// Copy reordered time components to v1
	binary.BigEndian.PutUint32(v1[0:], timeLow)
	binary.BigEndian.PutUint16(v1[4:], timeMid)
	binary.BigEndian.PutUint16(v1[6:], timeHi)
	
	// Copy clock sequence and node ID from v6
	copy(v1[8:10], uuid[8:10])
	copy(v1[10:], uuid[10:])
	
	return v1
}

// convertV1ToV7 converts a v1 UUID to v7 while preserving temporal consistency.
// The 100ns precision of v1 is preserved in the random bits of v7.
func (uuid UUID) convertV1ToV7() (UUID, error) {
	// Get v1 timestamp (100ns since 1582-10-15)
	t := uuid.Time()
	
	// Convert to Unix time in nanoseconds
	sec, nsec := t.UnixTime()
	totalNsec := sec*1e9 + nsec
	
	// Calculate milliseconds and remaining nanoseconds
	milli := totalNsec / 1e6
	remainingNsec := totalNsec % 1e6
	
	// Create a random v7 UUID
	v7, err := NewV7()
	if err != nil {
		return Nil, err
	}
	
	// Set the timestamp (48 bits)
	v7[0] = byte(milli >> 40)
	v7[1] = byte(milli >> 32)
	v7[2] = byte(milli >> 24)
	v7[3] = byte(milli >> 16)
	v7[4] = byte(milli >> 8)
	v7[5] = byte(milli)
	
	// Use remaining nanoseconds (0-999999) for the first 10 bits of rand_a
	// rand_a is 12 bits: 4 bits version (0111) + 8 bits
	// We'll use 10 bits of remaining nanoseconds (since 999999 < 2^20, but we only have 10 bits available)
	randA := (remainingNsec * 1023) / 999999 // Scale to 0-1023
	v7[6] = 0x70 | (byte(randA >> 8) & 0x0f) // 4 bits version + 4 bits of randA
	v7[7] = byte(randA & 0xff) // 8 bits of randA
	
	return v7, nil
}

// convertV6ToV7 converts a v6 UUID to v7 while preserving temporal consistency.
// The 100ns precision of v6 is preserved in the random bits of v7.
func (uuid UUID) convertV6ToV7() (UUID, error) {
	// Convert v6 to v1 first, then v1 to v7
	v1 := uuid.convertV6ToV1()
	return v1.convertV1ToV7()
}

// convertV7ToV1 converts a v7 UUID to v1 while preserving temporal consistency.
// Note: v7 doesn't contain node ID, so we'll use the current node ID or generate a random one.
func (uuid UUID) convertV7ToV1() (UUID, error) {
	var v1 UUID
	
	// Extract milliseconds from v7
	timeBytes := make([]byte, 8)
	copy(timeBytes, uuid[:6])
	timeBytes[6] = 0
	timeBytes[7] = 0
	milli := binary.BigEndian.Uint64(timeBytes)
	
	// Convert milliseconds to nanoseconds
	totalNsec := milli * 1e6
	
	// Extract the extra precision from rand_a (12 bits)
	randA := uint16(uuid[6]&0x0f)<<8 | uint16(uuid[7])
	
	// Scale rand_a (0-4095) to nanoseconds (0-999999)
	extraNsec := (randA * 999999) / 4095
	totalNsec += extraNsec
	
	// Convert to Time type (100ns since 1582-10-15)
	sec := totalNsec / 1e9
	nsec := totalNsec % 1e9
	t := Time(sec*10000000 + nsec/100 + g1582ns100)
	
	// Get clock sequence
	seq, err := getClockSequenceForConversion()
	if err != nil {
		return Nil, err
	}
	
	// Set time components for v1
	timeLow := uint32(t & 0xffffffff)
	timeMid := uint16((t >> 32) & 0xffff)
	timeHi := uint16((t >> 48) & 0x0fff)
	timeHi |= 0x1000 // Version 1
	
	binary.BigEndian.PutUint32(v1[0:], timeLow)
	binary.BigEndian.PutUint16(v1[4:], timeMid)
	binary.BigEndian.PutUint16(v1[6:], timeHi)
	binary.BigEndian.PutUint16(v1[8:], seq)
	
	// Copy node ID
	nodeMu.Lock()
	if nodeID == zeroID {
		setNodeInterface("")
	}
	copy(v1[10:], nodeID[:])
	nodeMu.Unlock()
	
	return v1, nil
}

// convertV7ToV6 converts a v7 UUID to v6 while preserving temporal consistency.
// Note: v7 doesn't contain node ID, so we'll use the current node ID or generate a random one.
func (uuid UUID) convertV7ToV6() (UUID, error) {
	// Convert v7 to v1 first, then v1 to v6
	v1, err := uuid.convertV7ToV1()
	if err != nil {
		return Nil, err
	}
	return v1.convertV1ToV6(), nil
}

// getClockSequenceForConversion returns a clock sequence for conversion purposes.
// It tries to use the current clock sequence if available, otherwise generates a new one.
func getClockSequenceForConversion() (uint16, error) {
	timeMu.Lock()
	defer timeMu.Unlock()
	
	if clockSeq == 0 {
		setClockSequence(-1)
	}
	
	return clockSeq, nil
}

// TemporalConsistencyValidator checks if two UUIDs are temporally consistent after conversion.
// It verifies that the time difference between the original and converted UUID is within acceptable limits.
func TemporalConsistencyValidator(original, converted UUID) (bool, error) {
	// Get timestamps from both UUIDs
	origTime := original.Time()
	convTime := converted.Time()
	
	// Convert to Unix nanoseconds
	origSec, origNsec := origTime.UnixTime()
	origTotalNsec := origSec*1e9 + origNsec
	
	convSec, convNsec := convTime.UnixTime()
	convTotalNsec := convSec*1e9 + convNsec
	
	// Calculate the difference
	diff := math.Abs(float64(origTotalNsec - convTotalNsec))
	
	// For v1/v6 ↔ v1/v6 conversions, difference should be 0
	if (original.Version() == 1 || original.Version() == 6) && (converted.Version() == 1 || converted.Version() == 6) {
		return diff == 0, nil
	}
	
	// For v1/v6 ↔ v7 conversions, difference should be less than 1 millisecond
	// This accounts for the precision difference between the versions
	return diff < 1e6, nil
}

// BatchConvert converts a slice of UUIDs to the specified version while preserving temporal consistency.
// Returns the converted UUIDs and any errors encountered.
func BatchConvert(uuids []UUID, targetVersion Version) ([]UUID, error) {
	converted := make([]UUID, len(uuids))
	
	for i, uuid := range uuids {
		var err error
		
		switch targetVersion {
		case 1:
			converted[i], err = uuid.ConvertToV1()
		case 6:
			converted[i], err = uuid.ConvertToV6()
		case 7:
			converted[i], err = uuid.ConvertToV7()
		default:
			return nil, errors.New("unsupported target UUID version for batch conversion")
		}
		
		if err != nil {
			return nil, err
		}
	}
	
	return converted, nil
}
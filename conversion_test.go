// Copyright 2023 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package uuid

import (
	"testing"
	"time"
)

func TestConvertV1ToV6(t *testing.T) {
	// Create a v1 UUID
	v1, err := NewUUID()
	if err != nil {
		t.Fatalf("Failed to create v1 UUID: %v", err)
	}
	
	// Convert to v6
	v6, err := v1.ConvertToV6()
	if err != nil {
		t.Fatalf("Failed to convert v1 to v6: %v", err)
	}
	
	// Check version
	if v6.Version() != 6 {
		t.Fatalf("Expected version 6, got %d", v6.Version())
	}
	
	// Check variant
	if v6.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v6.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v1, v6)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v1 and v6 UUIDs should be temporally consistent")
	}
	
	// Check that converting back to v1 gives the same result
	v1Back, err := v6.ConvertToV1()
	if err != nil {
		t.Fatalf("Failed to convert v6 back to v1: %v", err)
	}
	
	if v1 != v1Back {
		t.Fatalf("Converting v1->v6->v1 should give the same UUID")
	}
}

func TestConvertV6ToV1(t *testing.T) {
	// Create a v6 UUID
	v6, err := NewV6()
	if err != nil {
		t.Fatalf("Failed to create v6 UUID: %v", err)
	}
	
	// Convert to v1
	v1, err := v6.ConvertToV1()
	if err != nil {
		t.Fatalf("Failed to convert v6 to v1: %v", err)
	}
	
	// Check version
	if v1.Version() != 1 {
		t.Fatalf("Expected version 1, got %d", v1.Version())
	}
	
	// Check variant
	if v1.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v1.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v6, v1)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v6 and v1 UUIDs should be temporally consistent")
	}
	
	// Check that converting back to v6 gives the same result
	v6Back, err := v1.ConvertToV6()
	if err != nil {
		t.Fatalf("Failed to convert v1 back to v6: %v", err)
	}
	
	if v6 != v6Back {
		t.Fatalf("Converting v6->v1->v6 should give the same UUID")
	}
}

func TestConvertV1ToV7(t *testing.T) {
	// Create a v1 UUID
	v1, err := NewUUID()
	if err != nil {
		t.Fatalf("Failed to create v1 UUID: %v", err)
	}
	
	// Convert to v7
	v7, err := v1.ConvertToV7()
	if err != nil {
		t.Fatalf("Failed to convert v1 to v7: %v", err)
	}
	
	// Check version
	if v7.Version() != 7 {
		t.Fatalf("Expected version 7, got %d", v7.Version())
	}
	
	// Check variant
	if v7.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v7.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v1, v7)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v1 and v7 UUIDs should be temporally consistent")
	}
}

func TestConvertV7ToV1(t *testing.T) {
	// Create a v7 UUID
	v7, err := NewV7()
	if err != nil {
		t.Fatalf("Failed to create v7 UUID: %v", err)
	}
	
	// Convert to v1
	v1, err := v7.ConvertToV1()
	if err != nil {
		t.Fatalf("Failed to convert v7 to v1: %v", err)
	}
	
	// Check version
	if v1.Version() != 1 {
		t.Fatalf("Expected version 1, got %d", v1.Version())
	}
	
	// Check variant
	if v1.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v1.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v7, v1)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v7 and v1 UUIDs should be temporally consistent")
	}
}

func TestConvertV6ToV7(t *testing.T) {
	// Create a v6 UUID
	v6, err := NewV6()
	if err != nil {
		t.Fatalf("Failed to create v6 UUID: %v", err)
	}
	
	// Convert to v7
	v7, err := v6.ConvertToV7()
	if err != nil {
		t.Fatalf("Failed to convert v6 to v7: %v", err)
	}
	
	// Check version
	if v7.Version() != 7 {
		t.Fatalf("Expected version 7, got %d", v7.Version())
	}
	
	// Check variant
	if v7.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v7.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v6, v7)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v6 and v7 UUIDs should be temporally consistent")
	}
}

func TestConvertV7ToV6(t *testing.T) {
	// Create a v7 UUID
	v7, err := NewV7()
	if err != nil {
		t.Fatalf("Failed to create v7 UUID: %v", err)
	}
	
	// Convert to v6
	v6, err := v7.ConvertToV6()
	if err != nil {
		t.Fatalf("Failed to convert v7 to v6: %v", err)
	}
	
	// Check version
	if v6.Version() != 6 {
		t.Fatalf("Expected version 6, got %d", v6.Version())
	}
	
	// Check variant
	if v6.Variant() != RFC4122 {
		t.Fatalf("Expected variant RFC4122, got %d", v6.Variant())
	}
	
	// Check temporal consistency
	consistent, err := TemporalConsistencyValidator(v7, v6)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v7 and v6 UUIDs should be temporally consistent")
	}
}

func TestBatchConvert(t *testing.T) {
	// Create a batch of mixed version UUIDs
	uuids := make([]UUID, 0, 100)
	
	// Add v1 UUIDs
	for i := 0; i < 30; i++ {
		v1, err := NewUUID()
		if err != nil {
			t.Fatalf("Failed to create v1 UUID: %v", err)
		}
		uuids = append(uuids, v1)
	}
	
	// Add v6 UUIDs
	for i := 0; i < 30; i++ {
		v6, err := NewV6()
		if err != nil {
			t.Fatalf("Failed to create v6 UUID: %v", err)
		}
		uuids = append(uuids, v6)
	}
	
	// Add v7 UUIDs
	for i := 0; i < 40; i++ {
		v7, err := NewV7()
		if err != nil {
			t.Fatalf("Failed to create v7 UUID: %v", err)
		}
		uuids = append(uuids, v7)
	}
	
	// Test batch conversion to v1
	v1Batch, err := BatchConvert(uuids, 1)
	if err != nil {
		t.Fatalf("Failed to batch convert to v1: %v", err)
	}
	
	for i, uuid := range v1Batch {
		if uuid.Version() != 1 {
			t.Errorf("Expected version 1 for UUID %d, got %d", i, uuid.Version())
		}
		
		consistent, err := TemporalConsistencyValidator(uuids[i], uuid)
		if err != nil {
			t.Fatalf("Failed to validate temporal consistency for UUID %d: %v", i, err)
		}
		if !consistent {
			t.Errorf("UUID %d should be temporally consistent after conversion to v1", i)
		}
	}
	
	// Test batch conversion to v6
	v6Batch, err := BatchConvert(uuids, 6)
	if err != nil {
		t.Fatalf("Failed to batch convert to v6: %v", err)
	}
	
	for i, uuid := range v6Batch {
		if uuid.Version() != 6 {
			t.Errorf("Expected version 6 for UUID %d, got %d", i, uuid.Version())
		}
		
		consistent, err := TemporalConsistencyValidator(uuids[i], uuid)
		if err != nil {
			t.Fatalf("Failed to validate temporal consistency for UUID %d: %v", i, err)
		}
		if !consistent {
			t.Errorf("UUID %d should be temporally consistent after conversion to v6", i)
		}
	}
	
	// Test batch conversion to v7
	v7Batch, err := BatchConvert(uuids, 7)
	if err != nil {
		t.Fatalf("Failed to batch convert to v7: %v", err)
	}
	
	for i, uuid := range v7Batch {
		if uuid.Version() != 7 {
			t.Errorf("Expected version 7 for UUID %d, got %d", i, uuid.Version())
		}
		
		consistent, err := TemporalConsistencyValidator(uuids[i], uuid)
		if err != nil {
			t.Fatalf("Failed to validate temporal consistency for UUID %d: %v", i, err)
		}
		if !consistent {
			t.Errorf("UUID %d should be temporally consistent after conversion to v7", i)
		}
	}
}

func TestTemporalConsistencyValidator(t *testing.T) {
	// Create a v1 UUID
	v1, err := NewUUID()
	if err != nil {
		t.Fatalf("Failed to create v1 UUID: %v", err)
	}
	
	// Create a v6 UUID from the same time
	v6 := v1.convertV1ToV6()
	
	// They should be temporally consistent
	consistent, err := TemporalConsistencyValidator(v1, v6)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if !consistent {
		t.Fatalf("v1 and v6 from the same time should be temporally consistent")
	}
	
	// Create a v7 UUID
	v7, err := NewV7()
	if err != nil {
		t.Fatalf("Failed to create v7 UUID: %v", err)
	}
	
	// Wait a bit
	time.Sleep(2 * time.Millisecond)
	
	// Create another v7 UUID
	v7Later, err := NewV7()
	if err != nil {
		t.Fatalf("Failed to create v7 UUID: %v", err)
	}
	
	// They should not be temporally consistent
	consistent, err = TemporalConsistencyValidator(v7, v7Later)
	if err != nil {
		t.Fatalf("Failed to validate temporal consistency: %v", err)
	}
	if consistent {
		t.Fatalf("v7 UUIDs created at different times should not be temporally consistent")
	}
}
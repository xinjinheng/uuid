// Copyright 2017 Google Inc.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// +build !js

package uuid

import (
	"net"
	"time"
)

var (
	// cached list of interfaces with expiration time
	cachedInterfaces []net.Interface
	cacheExpiration  time.Time
	// Cache expires after 10 seconds
	cacheTTL = 10 * time.Second
)

// getHardwareInterface returns the name and hardware address of interface name.
// If name is "" then the name and hardware address of one of the system's
// interfaces is returned.  If no interfaces are found (name does not exist or
// there are no interfaces) then "", nil is returned.
//
// Only addresses of at least 6 bytes are returned.
func getHardwareInterface(name string) (string, []byte) {
	// Check if cache is still valid
	now := time.Now()
	if cachedInterfaces == nil || now.After(cacheExpiration) {
		// Cache is expired, refresh it
		var err error
		newInterfaces, err := net.Interfaces()
		if err == nil {
			cachedInterfaces = newInterfaces
			cacheExpiration = now.Add(cacheTTL)
		}
	}
	
	// Try to find the interface in the cached list
	for _, ifs := range cachedInterfaces {
		if len(ifs.HardwareAddr) >= 6 && (name == "" || name == ifs.Name) {
			return ifs.Name, ifs.HardwareAddr
		}
	}
	
	// If not found in cache, try to refresh again (double-check)
	newInterfaces, err := net.Interfaces()
	if err == nil {
		cachedInterfaces = newInterfaces
		cacheExpiration = now.Add(cacheTTL)
		for _, ifs := range newInterfaces {
			if len(ifs.HardwareAddr) >= 6 && (name == "" || name == ifs.Name) {
				return ifs.Name, ifs.HardwareAddr
			}
		}
	}
	
	return "", nil
}

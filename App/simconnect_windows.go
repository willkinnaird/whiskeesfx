//go:build windows

package main

// Shared SimConnect bits for the app's own connections (parked aircraft lights, parked_windows.go). CameraFX keeps
// its own connection in package camera.

import (
	"fmt"
	"syscall"

	"whiskeesfx/camera"
)

const (
	scRecvException = 1
	scRecvQuit      = 3
	scRecvSimObject = 8
	scRecvAssigned  = 12
	scFloat64       = 4
	scPeriodOnce    = 1
	scUnused        = 0xFFFFFFFF
	scPriority      = 1    // SIMCONNECT_GROUP_PRIORITY_HIGHEST
	scFlagPriority  = 0x10 // SIMCONNECT_EVENT_FLAG_GROUPID_IS_PRIORITY
)

// scInitPos is SIMCONNECT_DATA_INITPOSITION.
type scInitPos struct {
	Lat, Lon, Alt, Pitch, Bank, Heading float64
	OnGround, Airspeed                  uint32
}

func simConnectDLL() (*syscall.DLL, error) {
	for _, p := range camera.FindAll("SimConnect.dll") {
		if d, err := syscall.LoadDLL(p); err == nil {
			return d, nil
		}
	}
	return nil, fmt.Errorf("SimConnect.dll wasn't found. CameraFX's Setup page says where to get it.")
}

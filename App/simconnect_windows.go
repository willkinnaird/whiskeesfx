//go:build windows

package main

// SimConnect bits shared by the parked AI lights (parked_windows.go). They used to live with the police car test
// spawner, which was removed.

import (
	"fmt"
	"syscall"

	"whiskeesfx/camera"
)

const (
	scRecvQuit     = 3
	scRecvAssigned = 12
	scFloat64      = 4
	scUnused       = 0xFFFFFFFF
	scPriority     = 1    // SIMCONNECT_GROUP_PRIORITY_HIGHEST
	scFlagPriority = 0x10 // SIMCONNECT_EVENT_FLAG_GROUPID_IS_PRIORITY
)

func simConnectDLL() (*syscall.DLL, error) {
	for _, p := range camera.FindAll("SimConnect.dll") {
		if d, err := syscall.LoadDLL(p); err == nil {
			return d, nil
		}
	}
	return nil, fmt.Errorf("SimConnect.dll wasn't found. CameraFX's Setup page says where to get it.")
}

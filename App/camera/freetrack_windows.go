//go:build windows

package camera

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Layout of opentrack/FreeTrack's FTHeap ("FT_SharedMem"), read by NPClient64.dll inside MSFS.
type ftHeap struct {
	DataID              uint32
	CamWidth, CamHeight int32
	Yaw, Pitch, Roll    float32
	X, Y, Z             float32
	RawYaw, RawPitch    float32
	RawRoll             float32
	RawX, RawY, RawZ    float32
	Pts                 [8]float32
	GameID              int32
	Table               [2]int32
	GameID2             int32
}

type FreeTrack struct {
	h    syscall.Handle
	addr uintptr
	heap *ftHeap
}

// Close hands the camera back to the sim and lets go of the shared memory.
func (f *FreeTrack) Close() {
	for i := 0; i < 5; i++ {
		f.Write(Pose{})
		time.Sleep(20 * time.Millisecond)
	}
	syscall.UnmapViewOfFile(f.addr)
	syscall.CloseHandle(f.h)
}

func OpenFreeTrack() (*FreeTrack, error) {
	name, _ := syscall.UTF16PtrFromString("FT_SharedMem")
	size := uint32(unsafe.Sizeof(ftHeap{}))
	h, err := syscall.CreateFileMapping(syscall.InvalidHandle, nil, syscall.PAGE_READWRITE, 0, size, name)
	if h == 0 {
		return nil, fmt.Errorf("CreateFileMapping: %w", err)
	}
	addr, err := syscall.MapViewOfFile(h, syscall.FILE_MAP_WRITE, 0, 0, uintptr(size))
	if addr == 0 {
		syscall.CloseHandle(h)
		return nil, fmt.Errorf("MapViewOfFile: %w", err)
	}
	ft := &FreeTrack{h: h, addr: addr, heap: (*ftHeap)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))}
	ft.heap.CamWidth, ft.heap.CamHeight = 640, 480
	return ft, nil
}

func (f *FreeTrack) Write(p Pose) {
	d := f.heap
	d.X, d.Y, d.Z = float32(p.X), float32(p.Y), float32(p.Z)
	d.Yaw, d.Pitch, d.Roll = float32(p.Yaw), float32(p.Pitch), float32(p.Roll)
	d.RawX, d.RawY, d.RawZ = d.X, d.Y, d.Z
	d.RawYaw, d.RawPitch, d.RawRoll = d.Yaw, d.Pitch, d.Roll
	// Same handshake opentrack does: acknowledge the game ID with an all-zero (no encryption) table.
	if gid := atomic.LoadInt32(&d.GameID); gid != atomic.LoadInt32(&d.GameID2) {
		atomic.StoreInt32(&d.Table[0], 0)
		atomic.StoreInt32(&d.Table[1], 0)
		atomic.StoreInt32(&d.GameID2, gid)
	}
	atomic.AddUint32(&d.DataID, 1)
}

// ---- NPClient registry setup (HKCU\Software\NaturalPoint\NATURALPOINT\NPClient Location, "Path")

var (
	advapi           = syscall.NewLazyDLL("advapi32.dll")
	procRegCreateKey = advapi.NewProc("RegCreateKeyExW")
	procRegSetValue  = advapi.NewProc("RegSetValueExW")
	npKeyPath        = `Software\NaturalPoint\NATURALPOINT\NPClient Location`
)

func readNPClientPath() string {
	var k syscall.Handle
	kp, _ := syscall.UTF16PtrFromString(npKeyPath)
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, kp, 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	vn, _ := syscall.UTF16PtrFromString("Path")
	buf := make([]uint16, 1024)
	n := uint32(len(buf) * 2)
	var typ uint32
	if syscall.RegQueryValueEx(k, vn, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n) != nil {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func writeNPClientPath(dir string) error {
	if !strings.HasSuffix(dir, `\`) {
		dir += `\`
	}
	var k syscall.Handle
	kp, _ := syscall.UTF16PtrFromString(npKeyPath)
	r, _, _ := procRegCreateKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(kp)), 0, 0, 0,
		uintptr(syscall.KEY_WRITE), 0, uintptr(unsafe.Pointer(&k)), 0)
	if r != 0 {
		return fmt.Errorf("RegCreateKeyEx error %d", r)
	}
	defer syscall.RegCloseKey(k)
	vn, _ := syscall.UTF16PtrFromString("Path")
	val, _ := syscall.UTF16FromString(dir)
	r, _, _ = procRegSetValue.Call(uintptr(k), uintptr(unsafe.Pointer(vn)), 0, syscall.REG_SZ,
		uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2))
	if r != 0 {
		return fmt.Errorf("RegSetValueEx error %d", r)
	}
	return nil
}

// CheckTracking says whether MSFS will load an NPClient64.dll that reads FreeTrack shared memory. It only looks.
func CheckTracking() TrackingStatus {
	cur := readNPClientPath()
	if cur != "" && isFile(filepath.Join(cur, npDLL)) {
		l := strings.ToLower(cur)
		if strings.Contains(l, "naturalpoint") || strings.Contains(l, "trackir") {
			return TrackingStatus{"warn", "MSFS is set up for TrackIR's own software, which CameraFX can't move the camera through.", cur, len(hookDirs(cur)) > 0}
		}
		return TrackingStatus{"ok", "MSFS is set up to take camera movement.", cur, false}
	}
	if len(hookDirs("")) > 0 {
		return TrackingStatus{"warn", "MSFS isn't set up to take camera movement yet.", "", true}
	}
	return TrackingStatus{"error", npDLL + " isn't on this PC.", "", false}
}

// hookDirs: folders with an NPClient64.dll that MSFS could use, other than the one it has now.
func hookDirs(not string) []string {
	var out []string
	for _, p := range FindAll(npDLL) {
		d := filepath.Dir(p)
		l := strings.ToLower(d)
		if !strings.EqualFold(d, filepath.Clean(not)) && !strings.Contains(l, "naturalpoint") && !strings.Contains(l, "trackir") {
			out = append(out, d)
		}
	}
	return out
}

// UseHook points MSFS at the head-tracking DLL that was found. Only ever called when the person presses the button.
func UseHook() error {
	was := readNPClientPath()
	d := hookDirs(was)
	if len(d) == 0 {
		return errMissing(npDLL)
	}
	if err := writeNPClientPath(d[0]); err != nil {
		return err
	}
	logf("MSFS head tracking now uses %s (it was %q)", d[0], was)
	return nil
}

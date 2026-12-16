package main

// The window is Edge in app mode, so without this Windows files its taskbar button under Microsoft Edge, logo and all.
// Giving the window its own identity (an AppUserModelID) makes it WhiskeesFX's: own icon, own name, own group, and
// pinning it starts WhiskeesFX instead of Edge.

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const appID = "Whiskee.WhiskeesFX"

var (
	ole32                = syscall.NewLazyDLL("ole32.dll")
	pCoInitializeEx      = ole32.NewProc("CoInitializeEx")
	pCoUninitialize      = ole32.NewProc("CoUninitialize")
	pSHGetPropStoreForWn = shell32.NewProc("SHGetPropertyStoreForWindow")
	taskbarIcons         [2]uintptr // small, big: kept as long as the app runs, because the window uses them
)

type propKey struct {
	fmtid syscall.GUID
	pid   uint32
}

type propVariant struct { // a VT_LPWSTR PROPVARIANT
	vt  uint16
	_   [3]uint16
	str *uint16
	_   uintptr
}

var (
	iidPropertyStore = syscall.GUID{Data1: 0x886D8EEB, Data2: 0x8CF2, Data3: 0x4446, Data4: [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	fmtAppUserModel  = syscall.GUID{Data1: 0x9F4C2855, Data2: 0x9F79, Data3: 0x4B39, Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}
)

// propStore is the start of IPropertyStore: GetValue is method 5, SetValue 6, Commit 7.
type propStore struct{ vtbl *[8]uintptr }

func (s *propStore) set(pid uint32, text string) bool {
	k := propKey{fmtAppUserModel, pid}
	v := propVariant{vt: 31, str: u16(text)}
	r, _, _ := syscall.SyscallN(s.vtbl[6], uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&v)))
	runtime.KeepAlive(v)
	return int32(r) >= 0
}

// setWindowIdentity must run on a locked thread with COM started.
func setWindowIdentity(h uintptr, exe string) bool {
	if pSHGetPropStoreForWn.Find() != nil {
		return false
	}
	var s *propStore
	if r, _, _ := pSHGetPropStoreForWn.Call(h, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&s))); int32(r) < 0 || s == nil {
		return false
	}
	defer syscall.SyscallN(s.vtbl[2], uintptr(unsafe.Pointer(s))) // Release
	// the identity goes last: Windows reads the others when it changes
	ok := s.set(2, `"`+exe+`"`) && s.set(4, "WhiskeesFX") && s.set(3, exe+",0") && s.set(5, appID)
	syscall.SyscallN(s.vtbl[7], uintptr(unsafe.Pointer(s))) // Commit
	return ok
}

func setWindowIcons(h uintptr) {
	if taskbarIcons[1] == 0 {
		hInst, _, _ := pGetModuleHandleW.Call(0)
		for i, px := range []uintptr{32, 64} { // drawn down to size, so they stay sharp on a scaled-up screen
			taskbarIcons[i], _, _ = pLoadImageW.Call(hInst, 1, 1 /* IMAGE_ICON */, px, px, 0)
		}
	}
	for i, ic := range taskbarIcons {
		if ic != 0 {
			pPostMessageW.Call(h, 0x0080 /* WM_SETICON */, uintptr(i), ic)
		}
	}
}

// brandWindowSoon waits for a just-opened window, then makes it ours. Edge sets the icon itself once the page has
// loaded, so ours is put back a few times in the first seconds.
func brandWindowSoon() {
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if r, _, _ := pCoInitializeEx.Call(0, 2 /* apartment threaded */); int32(r) >= 0 {
			defer pCoUninitialize.Call()
		}
		exe, err := os.Executable()
		if err != nil {
			return
		}
		var h uintptr
		for i := 0; i < 400 && h == 0; i++ {
			if h = findAppWindow(); h == 0 {
				time.Sleep(50 * time.Millisecond)
			}
		}
		if h == 0 {
			return
		}
		if !setWindowIdentity(h, exe) {
			logf("app", true, "Couldn't give the window its own taskbar icon, so it may show Microsoft Edge's")
		}
		for _, wait := range []time.Duration{0, 1, 2, 4, 8} {
			time.Sleep(wait * time.Second)
			if findAppWindow() != h {
				return
			}
			setWindowIcons(h)
		}
	}()
}

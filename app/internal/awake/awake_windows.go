//go:build windows

package awake

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procSetThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
	procGetSystemPowerStatus    = kernel32.NewProc("GetSystemPowerStatus")
)

// The execution states a thread asks for (winbase.h).
const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

// systemPowerStatus is SYSTEM_POWER_STATUS.
type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

// system is Windows: a thread's execution state holds it awake while the
// thread keeps it, which is why the keeper's goroutine keeps its thread.
type system struct{}

// lockThread keeps the keeper on the thread whose execution state it set.
func lockThread() { runtime.LockOSThread() }

// onMains is true unless Windows says the computer runs on battery: with
// no answer, or no battery to ask about, it is taken to be plugged in.
func (system) onMains() bool {
	var status systemPowerStatus
	if ok, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status))); ok == 0 {
		return true
	}
	return status.ACLineStatus != 0 // 0 is offline (battery), 1 online, 255 unknown
}

func (system) hold(awake bool) {
	state := uintptr(esContinuous)
	if awake {
		state |= esSystemRequired
	}
	procSetThreadExecutionState.Call(state)
}

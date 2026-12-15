//go:build windows

package fonts

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// systemFamilies lists the families of DirectWrite's system font collection,
// the one the terminal's text is set in, under the names it finds them by:
// fonts installed for the current user included, each family once however
// many weights and styles it has, symbol fonts left out.
func systemFamilies() []Family {
	create := windows.NewLazySystemDLL("dwrite.dll").NewProc("DWriteCreateFactory")
	if create.Find() != nil {
		return nil
	}
	var factory unsafe.Pointer
	if hr, _, _ := create.Call(0 /* DWRITE_FACTORY_TYPE_SHARED */, uintptr(unsafe.Pointer(&iidDWriteFactory)),
		uintptr(unsafe.Pointer(&factory))); failed(hr) || factory == nil {
		return nil
	}
	defer release(factory)
	var collection unsafe.Pointer
	if failed(call(factory, 3 /* GetSystemFontCollection */, uintptr(unsafe.Pointer(&collection)), 0)) || collection == nil {
		return nil
	}
	defer release(collection)

	var out []Family
	count, _, _ := syscall.SyscallN(method(collection, 3 /* GetFontFamilyCount */), uintptr(collection))
	for i := range uint32(count) {
		var family unsafe.Pointer
		if failed(call(collection, 4 /* GetFontFamily */, uintptr(i), uintptr(unsafe.Pointer(&family)))) || family == nil {
			continue
		}
		if f, ok := describe(family); ok {
			out = append(out, f)
		}
		release(family)
	}
	return out
}

// describe returns a family's English name and whether it is monospaced.
func describe(family unsafe.Pointer) (Family, bool) {
	var names unsafe.Pointer
	if failed(call(family, 6 /* GetFamilyNames */, uintptr(unsafe.Pointer(&names)))) || names == nil {
		return Family{}, false
	}
	name := localized(names)
	release(names)
	if name == "" {
		return Family{}, false
	}
	var font unsafe.Pointer
	// GetFirstMatchingFont(DWRITE_FONT_WEIGHT_NORMAL, DWRITE_FONT_STRETCH_NORMAL, DWRITE_FONT_STYLE_NORMAL)
	if failed(call(family, 7, 400, 5, 0, uintptr(unsafe.Pointer(&font)))) || font == nil {
		return Family{Name: name}, true
	}
	defer release(font)
	if symbol, _, _ := syscall.SyscallN(method(font, 7 /* IsSymbolFont */), uintptr(font)); symbol != 0 {
		return Family{}, false
	}
	mono := false
	var font1 unsafe.Pointer
	if !failed(call(font, 0 /* QueryInterface */, uintptr(unsafe.Pointer(&iidDWriteFont1)), uintptr(unsafe.Pointer(&font1)))) && font1 != nil {
		r, _, _ := syscall.SyscallN(method(font1, 17 /* IsMonospacedFont */), uintptr(font1))
		mono = r != 0
		release(font1)
	}
	return Family{Name: name, Mono: mono}, true
}

// localized returns the en-us string of an IDWriteLocalizedStrings, else its first.
func localized(names unsafe.Pointer) string {
	var index uint32
	var exists int32
	locale, _ := windows.UTF16PtrFromString("en-us")
	if failed(call(names, 4 /* FindLocaleName */, uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(&index)),
		uintptr(unsafe.Pointer(&exists)))) || exists == 0 {
		index = 0
	}
	var n uint32
	if failed(call(names, 7 /* GetStringLength */, uintptr(index), uintptr(unsafe.Pointer(&n)))) || n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	if failed(call(names, 8 /* GetString */, uintptr(index), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))) {
		return ""
	}
	return windows.UTF16ToString(buf)
}

var (
	iidDWriteFactory = windows.GUID{Data1: 0xb859ee5a, Data2: 0xd838, Data3: 0x4b5b,
		Data4: [8]byte{0xa2, 0xe8, 0x1a, 0xdc, 0x7d, 0x93, 0xdb, 0x48}}
	iidDWriteFont1 = windows.GUID{Data1: 0xacd16696, Data2: 0x8c14, Data3: 0x4f5d,
		Data4: [8]byte{0x87, 0x7e, 0xfe, 0x3f, 0xc1, 0xd3, 0x27, 0x38}}
)

// method returns the i-th entry of a COM object's vtable.
func method(obj unsafe.Pointer, i int) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	return *(*uintptr)(unsafe.Add(vtbl, i*int(unsafe.Sizeof(uintptr(0)))))
}

func call(obj unsafe.Pointer, i int, args ...uintptr) uintptr {
	hr, _, _ := syscall.SyscallN(method(obj, i), append([]uintptr{uintptr(obj)}, args...)...)
	return hr
}

func release(obj unsafe.Pointer) { syscall.SyscallN(method(obj, 2), uintptr(obj)) }

func failed(hr uintptr) bool { return int32(hr) < 0 }

//go:build windows && amd64

// Only this file crosses the Windows ONNX Runtime v23 ABI.
// Slots from OrtApi in onnxruntime_c_api.h, range checked before use.
package main

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var table *[102]uintptr
var module *syscall.DLL
var env, config, memory uintptr

type Tensor struct {
	name  string
	dims  []int64
	data  []int64
	image []float32
}

func pin[T any](p *T, h *runtime.Pinner) uintptr { h.Pin(p); return uintptr(unsafe.Pointer(p)) }
func cstr(s string, h *runtime.Pinner) uintptr {
	p, err := syscall.BytePtrFromString(s)
	check(err)
	return pin(p, h)
}
func release(i int, p uintptr) {
	if p != 0 {
		syscall.SyscallN(table[i], p)
	}
}
func call(i int, args ...uintptr) {
	status, _, _ := syscall.SyscallN(table[i], args...)
	if status != 0 {
		release(93, status)
		panic(fmt.Sprintf("ONNX error %d", i))
	}
}
func initRuntime() {
	var h runtime.Pinner
	defer h.Unpin()
	var err error
	module, err = syscall.LoadDLL(filepath.Join(root, "onnxruntime.dll"))
	check(err)
	f, err := module.FindProc("OrtGetApiBase")
	check(err)
	base, _, _ := f.Call()
	if base == 0 {
		panic("ORT base")
	}
	ptr, _, _ := syscall.SyscallN(*(*uintptr)(unsafe.Pointer(base)), 23)
	if ptr == 0 {
		panic("ORT version")
	}
	table = (*[102]uintptr)(unsafe.Pointer(ptr))
	call(3, 3, cstr("DOXIM", &h), pin(&env, &h))
	call(69, 1, 0, pin(&memory, &h))
}
func loadModel(file string, threads int) uintptr {
	var h runtime.Pinner
	defer h.Unpin()
	wide, e := syscall.UTF16PtrFromString(filepath.Join(root, file))
	check(e)
	var opt, session uintptr
	call(10, pin(&opt, &h))
	defer release(100, opt)
	call(24, opt, uintptr(threads))
	call(25, opt, 1)
	call(7, env, pin(wide, &h), opt, pin(&session, &h))
	return session
}
func infer(session uintptr, feed []Tensor, keys []string) [][]float32 {
	var h runtime.Pinner
	defer h.Unpin()
	n := len(feed)
	names := make([]uintptr, n)
	values := make([]uintptr, n)
	for i, t := range feed {
		names[i] = cstr(t.name, &h)
		var ptr, size, dtype uintptr
		if len(t.data) > 0 {
			ptr = pin(&t.data[0], &h)
			size = uintptr(len(t.data) * 8)
			dtype = 7
		} else {
			ptr = pin(&t.image[0], &h)
			size = uintptr(len(t.image) * 4)
			dtype = 1
		}
		call(49, memory, ptr, size, pin(&t.dims[0], &h), uintptr(len(t.dims)), dtype, pin(&values[i], &h))
		defer release(96, values[i])
	}
	outs := make([]uintptr, len(keys))
	tags := make([]uintptr, len(keys))
	for i, k := range keys {
		tags[i] = cstr(k, &h)
	}
	defer func() {
		for _, o := range outs {
			release(96, o)
		}
	}()
	call(9, session, 0, pin(&names[0], &h), pin(&values[0], &h), uintptr(n), pin(&tags[0], &h), uintptr(len(tags)), pin(&outs[0], &h))
	result := make([][]float32, len(keys))
	for i, o := range outs {
		var info, count, ptr uintptr
		call(65, o, pin(&info, &h))
		defer release(99, info)
		call(64, info, pin(&count, &h))
		call(51, o, pin(&ptr, &h))
		if count == 0 || count > 30000000 || ptr == 0 {
			panic("output bounds")
		}
		result[i] = append([]float32(nil), unsafe.Slice((*float32)(unsafe.Pointer(ptr)), int(count))...)
	}
	return result
}
func pixels(data []byte, b, w, h int) []float32 {
	if len(data) != b*w*h {
		panic("bad image")
	}
	ret := make([]float32, len(data)*3)
	for j := 0; j < b; j++ {
		for i := 0; i < w*h; i++ {
			x := float32(data[j*w*h+i])/127.5 - 1
			for c := 0; c < 3; c++ {
				ret[(j*3+c)*w*h+i] = x
			}
		}
	}
	return ret
}
func imageRun(det bool, data []byte, w, h, n int) []byte {
	if det {
		if detSess == 0 {
			detSess = loadModel("det.onnx", 3)
		}
	} else if recSess == 0 {
		recSess = loadModel("rec.onnx", 3)
	}
	session := recSess
	if det {
		session = detSess
	}
	pred := infer(session, []Tensor{{name: "x", image: pixels(data, n, w, h), dims: []int64{int64(n), 3, int64(h), int64(w)}}}, []string{"fetch_name_0"})[0]
	if det {
		if len(pred) != len(data) {
			panic("map shape")
		}
		for i, v := range pred {
			// float32 sigmoid may return 1 + 1 ULP. Only tolerate roundoff.
			if !(v >= -1e-6 && v <= 1.000001) {
				panic("score")
			}
			data[i] = byte(math.Round(min(1.0, max(0.0, float64(v))) * 255))
		}
		return data
	}
	vocab := len(chars)
	steps := len(pred) / (n * vocab)
	if steps == 0 || steps*n*vocab != len(pred) {
		panic("recognition shape")
	}
	lines := make([]any, n)
	for j := 0; j < n; j++ {
		s := ""
		last, used := 0, 0
		var prob float64
		for i := 0; i < steps; i++ {
			off := (j*steps + i) * vocab
			row := pred[off : off+vocab]
			index := 0
			for k, x := range row {
				if !(x >= -1e-6 && x <= 1.000001) {
					panic("score")
				}
				if x > row[index] {
					index = k
				}
			}
			if index != last && index > 0 {
				s += chars[index]
				prob += float64(row[index])
				used++
			}
			last = index
		}
		lines[j] = map[string]any{"text": s, "score": prob / float64(max(1, used))}
	}
	return encode(lines)
}

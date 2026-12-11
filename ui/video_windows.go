package ui

import (
	"context"
	"errors"
	"image"
	"io"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	mfplat      = windows.NewLazySystemDLL("mfplat.dll")
	mfreadwrite = windows.NewLazySystemDLL("mfreadwrite.dll")
	ole32       = windows.NewLazySystemDLL("ole32.dll")
	procStartup = mfplat.NewProc("MFStartup")
	procAttrs   = mfplat.NewProc("MFCreateAttributes")
	procType    = mfplat.NewProc("MFCreateMediaType")
	procReader  = mfreadwrite.NewProc("MFCreateSourceReaderFromURL")
	procCoInit  = ole32.NewProc("CoInitializeEx")
)

var (
	keyMajor      = guid("{48eba18e-f8c9-4687-bf11-0a74c9f96a8f}")
	keySubtype    = guid("{f7e34c9a-42e8-4714-b74b-cb29d72c35e5}")
	keyFrameSize  = guid("{1652c33d-d6b2-4012-b834-72030849a37d}")
	keyStride     = guid("{644b4e48-1e02-4516-b0eb-c01ca9d49ac6}")
	keyChannels   = guid("{37e48bf5-645e-4c5b-89de-ada9e29b696a}")
	keyRate       = guid("{5faeeae7-0290-4c31-9e8a-c534f68d9dba}")
	keyBits       = guid("{f2deb57f-40fa-4764-aa33-ed4f2d1ff669}")
	keyAlign      = guid("{322de230-9eeb-43bd-ab7a-ff412251541d}")
	keyBytesRate  = guid("{1aab75c8-cfef-451c-ab95-ac034b8e1731}")
	keyProcessing = guid("{fb394f3d-ccf1-42ee-bbb3-f9b845d5681d}")
	keyDuration   = guid("{6c990d33-bb8e-477a-8598-0d5d96fcd88a}")
	typeVideo     = guid("{73646976-0000-0010-8000-00aa00389b71}")
	typeAudio     = guid("{73647561-0000-0010-8000-00aa00389b71}")
	formatRGB32   = guid("{00000016-0000-0010-8000-00aa00389b71}")
	formatPCM     = guid("{00000001-0000-0010-8000-00aa00389b71}")
	timeFormat    = guid("{00000000-0000-0000-0000-000000000000}")
)

const (
	streamVideo = 0xFFFFFFFC
	streamAudio = 0xFFFFFFFD
	streamAll   = 0xFFFFFFFE
	streamMedia = 0xFFFFFFFF
	endOfStream = 2
)

func guid(s string) *windows.GUID {
	g, _ := windows.GUIDFromString(s)
	return &g
}

var started = sync.OnceValue(func() bool {
	r, _, _ := procStartup.Call(0x20070, 0)
	return int32(r) >= 0
})

func prepareMedia(done func(ok bool)) { done(mediaReady()) }

func mediaStatus() string { return "" }

func mediaReady() bool { return procStartup.Find() == nil && procReader.Find() == nil && started() }

func call(object, index uintptr, args ...uintptr) error {
	table := *(*uintptr)(address(object))
	function := *(*uintptr)(address(table + index*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(function, append([]uintptr{object}, args...)...)
	if int32(r) < 0 {
		return syscall.Errno(r)
	}
	return nil
}

func release(object uintptr) {
	if object != 0 {
		call(object, 2)
	}
}

func address(v uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&v)) }

func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

type propVariant struct {
	kind  uint16
	_     [6]byte
	value int64
	_     int64
}

type reader struct {
	object  uintptr
	scratch *struct {
		out    uintptr
		count  uint64
		small  uint32
		stream uint32
		flags  uint32
		stamp  int64
		data   uintptr
		max    uint32
		length uint32
		prop   propVariant
	}
}

func openReader(url string) (*reader, error) {
	if !started() {
		return nil, errors.New("media foundation unavailable")
	}
	runtime.LockOSThread()
	procCoInit.Call(0, 0)
	r := &reader{scratch: new(struct {
		out    uintptr
		count  uint64
		small  uint32
		stream uint32
		flags  uint32
		stamp  int64
		data   uintptr
		max    uint32
		length uint32
		prop   propVariant
	})}
	var attributes uintptr
	if hr, _, _ := procAttrs.Call(ptr(&attributes), 1); int32(hr) < 0 {
		return nil, syscall.Errno(hr)
	}
	defer release(attributes)
	call(attributes, 21, ptr(keyProcessing), 1)
	text := utf16.Encode([]rune(url + "\x00"))
	if hr, _, _ := procReader.Call(ptr(&text[0]), attributes, ptr(&r.object)); int32(hr) < 0 {
		return nil, syscall.Errno(hr)
	}
	return r, nil
}

func (r *reader) close() {
	release(r.object)
	runtime.UnlockOSThread()
}

func (r *reader) only(stream uintptr) error {
	call(r.object, 4, streamAll, 0)
	return call(r.object, 4, stream, 1)
}

func (r *reader) choose(stream uintptr, set func(mt uintptr)) error {
	var mt uintptr
	if hr, _, _ := procType.Call(ptr(&mt)); int32(hr) < 0 {
		return syscall.Errno(hr)
	}
	defer release(mt)
	set(mt)
	return call(r.object, 7, stream, 0, mt)
}

func (r *reader) current(stream uintptr) (uintptr, error) {
	var mt uintptr
	err := call(r.object, 6, stream, ptr(&mt))
	return mt, err
}

func (r *reader) seek(seconds float64) {
	r.scratch.prop = propVariant{kind: 20, value: int64(seconds * 1e7)}
	call(r.object, 8, ptr(timeFormat), ptr(&r.scratch.prop))
}

func (r *reader) length() float64 {
	r.scratch.prop = propVariant{}
	if call(r.object, 12, streamMedia, ptr(keyDuration), ptr(&r.scratch.prop)) != nil {
		return 0
	}
	return float64(r.scratch.prop.value) / 1e7
}

func (r *reader) next(stream uintptr) (data []byte, at float64, done bool, err error) {
	s := r.scratch
	var sample uintptr
	s.flags, s.stamp = 0, 0
	if err = call(r.object, 9, stream, 0, ptr(&s.stream), ptr(&s.flags), ptr(&s.stamp), ptr(&sample)); err != nil {
		return nil, 0, true, err
	}
	if s.flags&endOfStream != 0 {
		release(sample)
		return nil, 0, true, nil
	}
	if sample == 0 {
		return nil, 0, false, nil
	}
	defer release(sample)
	var buffer uintptr
	if err = call(sample, 41, ptr(&buffer)); err != nil {
		return nil, 0, false, err
	}
	defer release(buffer)
	if err = call(buffer, 3, ptr(&s.data), ptr(&s.max), ptr(&s.length)); err != nil {
		return nil, 0, false, err
	}
	data = append([]byte(nil), unsafe.Slice((*byte)(address(s.data)), s.length)...)
	call(buffer, 4)
	return data, float64(s.stamp) / 1e7, false, nil
}

func (r *reader) number(mt uintptr, key *windows.GUID, wide bool) uint64 {
	if wide {
		r.scratch.count = 0
		call(mt, 8, ptr(key), ptr(&r.scratch.count))
		return r.scratch.count
	}
	r.scratch.small = 0
	call(mt, 7, ptr(key), ptr(&r.scratch.small))
	return uint64(r.scratch.small)
}

func wait(ctx context.Context, until time.Time) bool {
	timer := time.NewTimer(time.Until(until))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}

func videoLength(url string) float64 {
	done := make(chan float64, 1)
	go func() {
		r, err := openReader(url)
		if err != nil {
			done <- 0
			return
		}
		defer r.close()
		done <- r.length()
	}()
	select {
	case length := <-done:
		return length
	case <-time.After(20 * time.Second):
		return 0
	}
}

func decodeVideo(ctx context.Context, url string, from float64, size image.Point, emit func(*image.RGBA, float64) bool) error {
	r, err := openReader(url)
	if err != nil {
		return err
	}
	defer r.close()
	if err = r.only(streamVideo); err != nil {
		return err
	}
	if err = r.choose(streamVideo, func(mt uintptr) {
		call(mt, 24, ptr(keyMajor), ptr(typeVideo))
		call(mt, 24, ptr(keySubtype), ptr(formatRGB32))
	}); err != nil {
		return err
	}
	mt, err := r.current(streamVideo)
	if err != nil {
		return err
	}
	frame := r.number(mt, keyFrameSize, true)
	stride := int(int32(r.number(mt, keyStride, false)))
	release(mt)
	width, height := int(frame>>32), int(uint32(frame))
	if width == 0 || height == 0 {
		return errors.New("no video")
	}
	flipped := stride < 0
	if stride == 0 {
		stride = width * 4
	}
	if stride < 0 {
		stride = -stride
	}
	if from > 0 {
		r.seek(from)
	}
	var start time.Time
	var first float64
	for ctx.Err() == nil {
		data, at, done, err := r.next(streamVideo)
		if done || err != nil {
			return err
		}
		if data == nil || at < from-0.05 || len(data) < stride*height {
			continue
		}
		picture := image.NewRGBA(image.Rectangle{Max: size})
		for y := 0; y < size.Y; y++ {
			row := y * height / size.Y
			if flipped {
				row = height - 1 - row
			}
			line := data[row*stride:]
			out := picture.Pix[y*picture.Stride:]
			for x := 0; x < size.X; x++ {
				p := line[(x*width/size.X)*4:]
				out[x*4], out[x*4+1], out[x*4+2], out[x*4+3] = p[2], p[1], p[0], 255
			}
		}
		if start.IsZero() {
			start, first = time.Now(), at
		}
		if !wait(ctx, start.Add(time.Duration((at-first)*float64(time.Second)))) || !emit(picture, at) {
			return nil
		}
	}
	return nil
}

func decodePCM(ctx context.Context, url string, from float64) (io.Reader, uint32, uint32, error) {
	ready := make(chan error, 1)
	format := make(chan [2]uint32, 1)
	pipe, writer := io.Pipe()
	go func() {
		r, err := openReader(url)
		if err != nil {
			ready <- err
			return
		}
		defer r.close()
		if err = r.only(streamAudio); err == nil {
			err = r.choose(streamAudio, func(mt uintptr) {
				call(mt, 24, ptr(keyMajor), ptr(typeAudio))
				call(mt, 24, ptr(keySubtype), ptr(formatPCM))
				call(mt, 21, ptr(keyChannels), 2)
				call(mt, 21, ptr(keyRate), 48000)
				call(mt, 21, ptr(keyBits), 16)
				call(mt, 21, ptr(keyAlign), 4)
				call(mt, 21, ptr(keyBytesRate), 48000*4)
			})
		}
		if err != nil {
			ready <- err
			return
		}
		mt, err := r.current(streamAudio)
		if err != nil {
			ready <- err
			return
		}
		rate, channels := uint32(r.number(mt, keyRate, false)), uint32(r.number(mt, keyChannels, false))
		release(mt)
		format <- [2]uint32{rate, channels}
		ready <- nil
		if from > 0 {
			r.seek(from)
		}
		var start time.Time
		var first float64
		for ctx.Err() == nil {
			data, at, done, err := r.next(streamAudio)
			if done || err != nil {
				break
			}
			if data == nil || at < from-0.05 {
				continue
			}
			if start.IsZero() {
				start, first = time.Now(), at
			}
			if !wait(ctx, start.Add(time.Duration((at-first)*float64(time.Second))-300*time.Millisecond)) {
				break
			}
			if _, err := writer.Write(data); err != nil {
				return
			}
		}
		writer.Close()
	}()
	if err := <-ready; err != nil {
		return nil, 0, 0, err
	}
	f := <-format
	go func() {
		<-ctx.Done()
		pipe.Close()
	}()
	return pipe, f[0], f[1], nil
}

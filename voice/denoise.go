//go:build !android

package voice

/*
#cgo CFLAGS: -I${SRCDIR}/../build/deps
#cgo LDFLAGS: -L${SRCDIR}/../build/deps -lrnnoise -lm
#cgo windows LDFLAGS: -lssp
#include "rnnoise.h"
*/
import "C"

const denoiseFrame = 480

type denoiser struct {
	state *C.DenoiseState
	in    []int16
}

func newDenoiser() *denoiser { return &denoiser{state: C.rnnoise_create(nil)} }

func (d *denoiser) close() { C.rnnoise_destroy(d.state) }

func (d *denoiser) process(pcm []int16) (out []int16) {
	d.in = append(d.in, pcm...)
	var frame [denoiseFrame]C.float
	for len(d.in) >= denoiseFrame*channels {
		for i := range frame {
			frame[i] = C.float((int(d.in[i*2]) + int(d.in[i*2+1])) / 2)
		}
		C.rnnoise_process_frame(d.state, &frame[0], &frame[0])
		for _, v := range frame {
			sample := int16(min(max(v, -32768), 32767))
			out = append(out, sample, sample)
		}
		d.in = d.in[denoiseFrame*channels:]
	}
	return out
}

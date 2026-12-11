package ui

import (
	"errors"
	"image"
	"time"

	"gioui.org/op/paint"
	rlottie "github.com/Benau/go_rlottie"
	"github.com/diamondburned/arikawa/v3/discord"
)

const lottieEdge = 160

func lottie(url string, data []byte) ([]paint.ImageOp, []time.Duration, error) {
	anim := rlottie.LottieAnimationFromData(string(data), url, "")
	if anim == nil {
		return nil, nil, errors.New("image: unsupported animation")
	}
	defer rlottie.LottieAnimationDestroy(anim)
	total, rate := rlottie.LottieAnimationGetTotalframe(anim), rlottie.LottieAnimationGetFramerate(anim)
	if total == 0 || rate <= 0 {
		return nil, nil, errors.New("image: empty animation")
	}
	step := max(uint(rate/30), 1)
	var frames []paint.ImageOp
	var ends []time.Duration
	for n := uint(0); n < total && len(frames) < maxFrames; n += step {
		out := image.NewRGBA(image.Rect(0, 0, lottieEdge, lottieEdge))
		rlottie.LottieAnimationRender(anim, n, out.Pix, lottieEdge, lottieEdge, uint(out.Stride))
		for i := 0; i < len(out.Pix); i += 4 {
			out.Pix[i], out.Pix[i+2] = out.Pix[i+2], out.Pix[i]
		}
		frames, ends = append(frames, paint.NewImageOp(out)), append(ends, time.Duration(float64(n+step)/rate*float64(time.Second)))
	}
	return frames, ends, nil
}

func stickerURL(id discord.StickerID, format discord.StickerFormatType) string {
	switch format {
	case discord.StickerFormatLottie:
		return "https://discord.com/stickers/" + id.String() + ".json"
	case discord.StickerFormatAPNG:
		return "https://media.discordapp.net/stickers/" + id.String() + ".png?size=160&passthrough=true"
	case stickerGIF:
		return "https://media.discordapp.net/stickers/" + id.String() + ".gif?size=160"
	}
	return "https://media.discordapp.net/stickers/" + id.String() + ".png?size=160"
}

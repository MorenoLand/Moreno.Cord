package client

import (
	"encoding/base64"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"google.golang.org/protobuf/encoding/protowire"
)

func fields(b []byte, each func(num protowire.Number, value []byte, number uint64)) {
	for len(b) > 0 {
		num, kind, n := protowire.ConsumeTag(b)
		if n < 0 {
			return
		}
		b = b[n:]
		var value []byte
		var number uint64
		switch kind {
		case protowire.BytesType:
			value, n = protowire.ConsumeBytes(b)
		case protowire.VarintType:
			number, n = protowire.ConsumeVarint(b)
		case protowire.Fixed64Type:
			number, n = protowire.ConsumeFixed64(b)
		default:
			n = protowire.ConsumeFieldValue(num, kind, b)
		}
		if n < 0 {
			return
		}
		each(num, value, number)
		b = b[n:]
	}
}

func frecency(total uint64, recent []uint64, now time.Time) float64 {
	if len(recent) == 0 {
		return 0
	}
	sum := 0.0
	for _, at := range recent {
		days := now.Sub(time.UnixMilli(int64(at))).Hours() / 24
		switch {
		case days <= 3:
			sum += 100
		case days <= 15:
			sum += 70
		case days <= 30:
			sum += 50
		case days <= 45:
			sum += 30
		case days <= 80:
			sum += 10
		}
	}
	return math.Ceil(float64(total) * sum / float64(len(recent)))
}

func (c *Client) Frequent() (emojis, reactions, stickers, commands []string, err error) {
	var out struct {
		Settings string `json:"settings"`
	}
	if err = c.RequestJSON(&out, "GET", api.EndpointMe+"/settings-proto/2"); err != nil {
		return nil, nil, nil, nil, err
	}
	data, err := base64.StdEncoding.DecodeString(out.Settings)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	now := time.Now()
	ranked := func(table []byte) (keys []string) {
		scores := map[string]float64{}
		fields(table, func(num protowire.Number, entry []byte, _ uint64) {
			if num != 1 {
				return
			}
			var key string
			var total uint64
			var recent []uint64
			fields(entry, func(num protowire.Number, value []byte, id uint64) {
				if num == 1 {
					if key = string(value); value == nil {
						key = strconv.FormatUint(id, 10)
					}
					return
				}
				fields(value, func(num protowire.Number, packed []byte, number uint64) {
					if num == 1 {
						total = number
					}
					if num != 2 {
						return
					}
					for len(packed) > 0 {
						at, n := protowire.ConsumeVarint(packed)
						if n < 0 {
							return
						}
						recent, packed = append(recent, at), packed[n:]
					}
					if number > 0 {
						recent = append(recent, number)
					}
				})
			})
			if score := frecency(total, recent, now); score > 0 {
				scores[key], keys = score, append(keys, key)
			}
		})
		slices.SortStableFunc(keys, func(a, b string) int { return int(scores[b] - scores[a]) })
		return keys[:min(len(keys), 42)]
	}
	fields(data, func(num protowire.Number, value []byte, _ uint64) {
		switch num {
		case 4:
			stickers = ranked(value)
		case 6:
			emojis = ranked(value)
		case 7:
			commands = ranked(value)
		case 13:
			reactions = ranked(value)
		}
	})
	return emojis, reactions, stickers, commands, nil
}

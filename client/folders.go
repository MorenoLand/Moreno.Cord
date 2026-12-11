package client

import (
	"slices"

	"github.com/diamondburned/arikawa/v3/discord"
	"google.golang.org/protobuf/encoding/protowire"
)

const guildFoldersSection protowire.Number = 14

func walkFields(b []byte, each func(num protowire.Number, raw, value []byte, number uint64)) {
	for len(b) > 0 {
		num, kind, tagLen := protowire.ConsumeTag(b)
		if tagLen < 0 {
			return
		}
		start, rest := b, b[tagLen:]
		var value []byte
		var number uint64
		var n int
		switch kind {
		case protowire.BytesType:
			value, n = protowire.ConsumeBytes(rest)
		case protowire.VarintType:
			number, n = protowire.ConsumeVarint(rest)
		case protowire.Fixed64Type:
			number, n = protowire.ConsumeFixed64(rest)
		default:
			n = protowire.ConsumeFieldValue(num, kind, rest)
		}
		if n < 0 {
			return
		}
		b = rest[n:]
		each(num, start[:len(start)-len(b)], value, number)
	}
}

func fixedIDs(b []byte) (ids []uint64) {
	walkFields(b, func(num protowire.Number, _ []byte, value []byte, number uint64) {
		if num != 1 {
			return
		}
		if value == nil {
			ids = append(ids, number)
			return
		}
		for len(value) > 0 {
			id, n := protowire.ConsumeFixed64(value)
			if n < 0 {
				return
			}
			ids, value = append(ids, id), value[n:]
		}
	})
	return
}

func folderID(b []byte) (id int64) {
	walkFields(b, func(num protowire.Number, _ []byte, value []byte, _ uint64) {
		if num != 2 {
			return
		}
		walkFields(value, func(inner protowire.Number, _ []byte, _ []byte, number uint64) {
			if inner == 1 {
				id = int64(number)
			}
		})
	})
	return
}

func folderMessage(raw []byte, ids []uint64) (out []byte) {
	walkFields(raw, func(num protowire.Number, field, _ []byte, _ uint64) {
		if num != 1 {
			out = append(out, field...)
		}
	})
	if len(ids) == 0 {
		return
	}
	var packed []byte
	for _, id := range ids {
		packed = protowire.AppendFixed64(packed, id)
	}
	return append(out, protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), packed)...)
}

func folderEdited(raw []byte, name string, color uint32) (out []byte) {
	walkFields(raw, func(num protowire.Number, field, _ []byte, _ uint64) {
		if num != 3 && num != 4 {
			out = append(out, field...)
		}
	})
	if name != "" {
		out = append(out, protowire.AppendBytes(protowire.AppendTag(nil, 3, protowire.BytesType), protowire.AppendString(protowire.AppendTag(nil, 1, protowire.BytesType), name))...)
	}
	if color != 0 {
		wrapped := protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), uint64(color))
		out = append(out, protowire.AppendBytes(protowire.AppendTag(nil, 4, protowire.BytesType), wrapped)...)
	}
	return
}

// SetFolder renames and recolours a folder and mirrors the change in the local ready settings.
func (c *Client) SetFolder(folder int64, name string, color uint32) error {
	if runes := []rune(name); len(runes) > 32 {
		name = string(runes[:32])
	}
	c.settingsWrite.Lock()
	defer c.settingsWrite.Unlock()
	if err := c.LoadSettings(); err != nil {
		return err
	}
	var folders [][]byte
	var positions [][]byte
	walkFields(c.section(guildFoldersSection), func(num protowire.Number, raw, value []byte, _ uint64) {
		switch num {
		case 1:
			folders = append(folders, append([]byte(nil), value...))
		case 2:
			positions = append(positions, append([]byte(nil), raw...))
		}
	})
	var out []byte
	for _, f := range folders {
		if folderID(f) == folder {
			f = folderEdited(f, name, color)
		}
		out = append(out, protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), f)...)
	}
	for _, p := range positions {
		out = append(out, p...)
	}
	if err := c.patchSection(guildFoldersSection, out); err != nil {
		return err
	}
	c.folderLock.Lock()
	defer c.folderLock.Unlock()
	if settings := c.Ready().UserSettings; settings != nil {
		for i := range settings.GuildFolders {
			if int64(settings.GuildFolders[i].ID) == folder {
				settings.GuildFolders[i].Name = name
				settings.GuildFolders[i].Color = discord.Color(color)
			}
		}
	}
	return nil
}

// MoveGuild puts a guild into the given folder, or out of every folder when folder is zero, and updates the local ready settings.
func (c *Client) MoveGuild(guild discord.GuildID, folder int64) error {
	c.settingsWrite.Lock()
	defer c.settingsWrite.Unlock()
	if err := c.LoadSettings(); err != nil {
		return err
	}
	var folders [][]byte
	var positions [][]byte
	walkFields(c.section(guildFoldersSection), func(num protowire.Number, raw, value []byte, _ uint64) {
		switch num {
		case 1:
			folders = append(folders, append([]byte(nil), value...))
		case 2:
			positions = append(positions, append([]byte(nil), raw...))
		}
	})
	var out []byte
	emit := func(msg []byte) {
		out = append(out, protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), msg)...)
	}
	for _, f := range folders {
		ids := fixedIDs(f)
		had := slices.Contains(ids, uint64(guild))
		kept := slices.DeleteFunc(ids, func(id uint64) bool { return id == uint64(guild) })
		if folder != 0 && folderID(f) == folder {
			kept = append(kept, uint64(guild))
		}
		if len(kept) > 0 {
			emit(folderMessage(f, kept))
		}
		if folder == 0 && had {
			emit(folderMessage(nil, []uint64{uint64(guild)}))
		}
	}
	for _, p := range positions {
		out = append(out, p...)
	}
	if err := c.patchSection(guildFoldersSection, out); err != nil {
		return err
	}
	c.folderLock.Lock()
	defer c.folderLock.Unlock()
	if settings := c.Ready().UserSettings; settings != nil {
		next := settings.GuildFolders[:0:0]
		for _, f := range settings.GuildFolders {
			had := slices.Contains(f.GuildIDs, guild)
			kept := slices.DeleteFunc(slices.Clone(f.GuildIDs), func(id discord.GuildID) bool { return id == guild })
			if folder != 0 && int64(f.ID) == folder {
				kept = append(kept, guild)
			}
			if len(kept) > 0 {
				entry := f
				entry.GuildIDs = kept
				next = append(next, entry)
			}
			if folder == 0 && had {
				entry := f
				entry.ID, entry.Name, entry.Color, entry.GuildIDs = 0, "", 0, []discord.GuildID{guild}
				next = append(next, entry)
			}
		}
		settings.GuildFolders = next
	}
	return nil
}

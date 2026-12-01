package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	icoHeaderSize = 6
	icoEntrySize  = 16
	icoTypeIcon   = 1
	maxImages     = 32

	// Resource types of the Windows resource format.
	rtIcon      = 3
	rtGroupIcon = 14
	// The id of the only icon group: Explorer shows the first group of an executable.
	iconGroupID = 1
)

// iconImage is one picture of an .ico file: the first 12 bytes of its directory entry (size, colors, planes, depth and
// data length, which a group entry repeats) and its data.
type iconImage struct {
	header [12]byte
	data   []byte
}

// resource is one leaf of the resource tree.
type resource struct {
	typeID, id uint16
	data       []byte
}

func parseICO(raw []byte) ([]iconImage, error) {
	if len(raw) < icoHeaderSize {
		return nil, errors.New("ico: shorter than its header")
	}
	le := binary.LittleEndian
	if le.Uint16(raw) != 0 || le.Uint16(raw[2:]) != icoTypeIcon {
		return nil, errors.New("ico: not an icon file")
	}
	count := int(le.Uint16(raw[4:]))
	if count == 0 || count > maxImages {
		return nil, fmt.Errorf("ico: %d images, want 1 to %d", count, maxImages)
	}
	directoryEnd := icoHeaderSize + count*icoEntrySize
	if len(raw) < directoryEnd {
		return nil, errors.New("ico: truncated directory")
	}
	images := make([]iconImage, count)
	for i := range images {
		entry := raw[icoHeaderSize+i*icoEntrySize:][:icoEntrySize]
		size, offset := uint64(le.Uint32(entry[8:])), uint64(le.Uint32(entry[12:]))
		if size == 0 || offset < uint64(directoryEnd) || offset+size > uint64(len(raw)) {
			return nil, fmt.Errorf("ico: image %d is outside the file", i)
		}
		copy(images[i].header[:], entry)
		images[i].data = raw[offset : offset+size]
	}
	return images, nil
}

// iconResources turns the pictures into the resources of an executable: one RT_ICON per picture (ids from 1) and the
// RT_GROUP_ICON that lists them, sorted by type and id as the resource directory requires.
func iconResources(images []iconImage) []resource {
	le := binary.LittleEndian
	resources := make([]resource, 0, len(images)+1)
	group := le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), icoTypeIcon), uint16(len(images))) //nolint:gosec // At most maxImages.
	for i, image := range images {
		id := uint16(i + 1) //nolint:gosec // At most maxImages.
		resources = append(resources, resource{typeID: rtIcon, id: id, data: image.data})
		// A group entry is the file entry with the data offset replaced by the resource id.
		group = le.AppendUint16(append(group, image.header[:]...), id)
	}
	return append(resources, resource{typeID: rtGroupIcon, id: iconGroupID, data: group})
}

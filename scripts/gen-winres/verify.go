package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	resourceDirectoryIndex = 2 // IMAGE_DIRECTORY_ENTRY_RESOURCE
	resourceLevels         = 3 // type, id, language
)

// verifyExecutable fails unless the resources of the windows executable are exactly want: same types, ids and bytes,
// nothing missing and nothing else. It reads the file as Windows does, through the resource data directory.
func verifyExecutable(path string, want []resource) error {
	f, err := pe.Open(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	got, err := readResources(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(got) != len(want) {
		return fmt.Errorf("%s: %d resources, want %d", path, len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.typeID != w.typeID || g.id != w.id || !bytes.Equal(g.data, w.data) {
			return fmt.Errorf("%s: resource type %d id %d differs from type %d id %d of %s",
				path, g.typeID, g.id, w.typeID, w.id, iconPath)
		}
	}
	return nil
}

// readResources returns the leaves of the resource tree in directory order.
func readResources(f *pe.File) ([]resource, error) {
	header, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok {
		return nil, errors.New("not a 64-bit executable")
	}
	directory := header.DataDirectory[resourceDirectoryIndex]
	if directory.VirtualAddress == 0 || directory.Size == 0 {
		return nil, errors.New("no resource directory")
	}
	var section []byte
	var base uint32
	for _, s := range f.Sections {
		if s.VirtualAddress == directory.VirtualAddress {
			data, err := s.Data()
			if err != nil {
				return nil, err
			}
			section, base = data, s.VirtualAddress
		}
	}
	if section == nil {
		return nil, errors.New("no section at the resource directory")
	}

	le := binary.LittleEndian
	slice := func(offset, size uint64) ([]byte, error) {
		if offset+size > uint64(len(section)) {
			return nil, errors.New("resource directory points outside its section")
		}
		return section[offset : offset+size], nil
	}
	var found []resource
	var walk func(offset uint32, ids []uint16) error
	walk = func(offset uint32, ids []uint16) error {
		table, err := slice(uint64(offset), directorySize)
		if err != nil {
			return err
		}
		named, numbered := le.Uint16(table[12:]), le.Uint16(table[14:])
		if named != 0 || numbered == 0 || numbered > maxImages {
			return fmt.Errorf("unexpected resource directory (%d named, %d numbered entries)", named, numbered)
		}
		for i := range uint64(numbered) {
			e, err := slice(uint64(offset)+directorySize+i*directoryEntry, directoryEntry)
			if err != nil {
				return err
			}
			id, target := uint16(le.Uint32(e)), le.Uint32(e[4:]) //nolint:gosec // Resource ids are 16 bits.
			isDirectory := target&subdirectoryFlag != 0
			path := append(ids[:len(ids):len(ids)], id)
			if isDirectory != (len(path) < resourceLevels) {
				return errors.New("resource tree does not have the three levels type, id and language")
			}
			if isDirectory {
				if err := walk(target&^subdirectoryFlag, path); err != nil {
					return err
				}
				continue
			}
			leaf, err := slice(uint64(target), dataEntrySize)
			if err != nil {
				return err
			}
			address := le.Uint32(leaf)
			if address < base {
				return errors.New("resource data before its section")
			}
			data, err := slice(uint64(address-base), uint64(le.Uint32(leaf[4:])))
			if err != nil {
				return err
			}
			found = append(found, resource{typeID: path[0], id: path[1], data: data})
		}
		return nil
	}
	if err := walk(0, nil); err != nil {
		return nil, err
	}
	return found, nil
}

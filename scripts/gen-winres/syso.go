package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
)

// Sizes and flags of the PE/COFF format (Microsoft "PE Format" specification).
const (
	fileHeaderSize    = 20
	sectionHeaderSize = 40
	relocationSize    = 10
	directorySize     = 16
	directoryEntry    = 8
	dataEntrySize     = 16
	dataAlignment     = 8

	relAMD64Addr32NB = 3          // 32-bit address relative to the image base
	symClassStatic   = 3          // the section symbol
	subdirectoryFlag = 0x80000000 // a directory entry that points to another directory
	languageEnUS     = 0x0409
)

// buildSyso returns a COFF object for windows/amd64 with one .rsrc section holding the resources, which must be sorted
// by type and id. The output depends only on the input (the time stamp is zero), so the build stays reproducible.
func buildSyso(resources []resource) []byte {
	section, relocations := buildSection(resources)
	le := binary.LittleEndian

	rawOffset := uint32(fileHeaderSize + sectionHeaderSize)
	relocOffset := rawOffset + length(section)
	symbolOffset := relocOffset + uint32(len(relocations))*relocationSize //nolint:gosec // A few resources.

	var out bytes.Buffer
	write := func(v any) { _ = binary.Write(&out, le, v) } // fixed-size values into a buffer cannot fail
	name := [8]uint8{'.', 'r', 's', 'r', 'c'}
	write(pe.FileHeader{
		Machine:              pe.IMAGE_FILE_MACHINE_AMD64,
		NumberOfSections:     1,
		PointerToSymbolTable: symbolOffset,
		NumberOfSymbols:      1,
	})
	write(pe.SectionHeader32{
		Name:                 name,
		SizeOfRawData:        length(section),
		PointerToRawData:     rawOffset,
		PointerToRelocations: relocOffset,
		NumberOfRelocations:  uint16(len(relocations)), //nolint:gosec // A few resources.
		Characteristics:      pe.IMAGE_SCN_CNT_INITIALIZED_DATA | pe.IMAGE_SCN_MEM_READ,
	})
	out.Write(section)
	for _, at := range relocations {
		write(pe.Reloc{VirtualAddress: at, SymbolTableIndex: 0, Type: relAMD64Addr32NB})
	}
	write(pe.COFFSymbol{Name: name, SectionNumber: 1, StorageClass: symClassStatic})
	write(uint32(4)) // an empty string table is its own size
	return out.Bytes()
}

// buildSection lays out the three directory levels (type, id, language), then the data entries, then the data. The
// returned offsets are the fields the linker must turn into image addresses.
func buildSection(resources []resource) (section []byte, relocations []uint32) {
	var types []uint16
	byType := map[uint16][]int{}
	for i, r := range resources {
		if _, seen := byType[r.typeID]; !seen {
			types = append(types, r.typeID)
		}
		byType[r.typeID] = append(byType[r.typeID], i)
	}

	tableSize := func(entries int) int { return directorySize + entries*directoryEntry }
	idTables := tableSize(len(types)) // where the second level starts
	languageTables := idTables
	for _, t := range types {
		languageTables += tableSize(len(byType[t]))
	}
	dataEntries := languageTables + len(resources)*tableSize(1)
	dataStart := align(dataEntries + len(resources)*dataEntrySize)

	le := binary.LittleEndian
	u32 := func(v int) uint32 { return uint32(v) } //nolint:gosec // Offsets inside a section of a few KiB.
	table := func(entries int) {
		section = append(section, make([]byte, directorySize-2)...) // flags, time stamp, version, named entries: zero
		section = le.AppendUint16(section, uint16(entries))         //nolint:gosec // A few resources.
	}
	entry := func(id uint16, target uint32) {
		section = le.AppendUint32(le.AppendUint32(section, uint32(id)), target)
	}

	table(len(types))
	next := idTables
	for _, t := range types {
		entry(t, u32(next)|subdirectoryFlag)
		next += tableSize(len(byType[t]))
	}
	next = languageTables
	for _, t := range types {
		table(len(byType[t]))
		for _, i := range byType[t] {
			entry(resources[i].id, u32(next)|subdirectoryFlag)
			next += tableSize(1)
		}
	}
	for i := range resources {
		table(1)
		entry(languageEnUS, u32(dataEntries+i*dataEntrySize))
	}
	offset := dataStart
	for _, r := range resources {
		relocations = append(relocations, length(section))
		// address (section offset until the linker relocates it), size, code page, reserved
		for _, v := range []uint32{u32(offset), length(r.data), 0, 0} {
			section = le.AppendUint32(section, v)
		}
		offset += align(len(r.data))
	}
	for _, r := range resources {
		section = append(section, make([]byte, align(len(section))-len(section))...)
		section = append(section, r.data...)
	}
	return append(section, make([]byte, align(len(section))-len(section))...), relocations
}

func align(n int) int { return (n + dataAlignment - 1) / dataAlignment * dataAlignment }

func length(b []byte) uint32 { return uint32(len(b)) } //nolint:gosec // A section of a few KiB.

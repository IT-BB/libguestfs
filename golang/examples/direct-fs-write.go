/* Example showing how to directly write file data to a filesystem image
 * without mounting the filesystem. This demonstrates low-level filesystem
 * manipulation by writing directly to disk offsets.
 */

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"libguestfs.org/guestfs"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <disk.img> <filename> <content>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "example: %s image.img HELLO.TXT \"Hello World\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Note: This is a simplified example for demonstration\n")
		os.Exit(1)
	}

	diskImage := os.Args[1]
	filename := strings.ToUpper(os.Args[2])
	content := os.Args[3]

	fmt.Printf("Writing file '%s' with content '%s' to disk image '%s'\n", filename, content, diskImage)

	// Create libguestfs handle
	g, errno := guestfs.Create()
	if errno != nil {
		panic(fmt.Sprintf("could not create handle: %s", errno))
	}
	defer g.Close()

	g.Set_trace(true)

	// Add disk image
	optargs := guestfs.OptargsAdd_drive{
		Format_is_set: true,
		Format:        "raw",
		Readonly_is_set: true,
		Readonly:      false,
	}
	if err := g.Add_drive(diskImage, &optargs); err != nil {
		panic(fmt.Sprintf("failed to add drive: %s", err))
	}

	// Launch backend
	if err := g.Launch(); err != nil {
		panic(fmt.Sprintf("failed to launch: %s", err))
	}
	defer g.Shutdown()

	devices, err := g.List_devices()
	if err != nil {
		panic(fmt.Sprintf("failed to list devices: %s", err))
	}
	if len(devices) == 0 {
		panic("no devices found")
	}

	device := devices[0]
	fmt.Printf("Working with device: %s\n", device)

	// Example: Write to a FAT12/16/32 filesystem
	// This is a simplified example - real implementation would need to parse
	// the filesystem structure properly
	
	// For demonstration, we'll write to some common offsets
	// In a real implementation, you would:
	// 1. Parse the boot sector to find filesystem type
	// 2. Read FAT tables to find free clusters
	// 3. Write directory entries
	// 4. Write file data to data clusters
	
	fmt.Println("\n=== Simplified Direct Filesystem Write ===")
	
	// Example offsets (these would be calculated dynamically in a real implementation)
	rootDirOffset := int64(5120)    // Example root directory offset
	fileDataOffset := int64(10240)  // Example file data area offset
	
	// Create a simple FAT directory entry structure
	type FATDirEntry struct {
		Name     [11]byte // 8.3 filename format
		Attr     byte     // File attributes
		Reserved [10]byte // Reserved bytes
		Cluster  uint16   // Starting cluster
		Size     uint32   // File size
	}
	
	dirEntry := FATDirEntry{}
	copy(dirEntry.Name[:], make83Name(filename))
	dirEntry.Attr = 0x20 // Archive attribute
	dirEntry.Size = uint32(len(content))
	dirEntry.Cluster = 0x002 // Example starting cluster

	// Write directory entry
	dirData := make([]byte, 32)
	binary.LittleEndian.PutUint16(dirData[26:28], dirEntry.Cluster)
	binary.LittleEndian.PutUint32(dirData[28:32], dirEntry.Size)
	copy(dirData[0:11], dirEntry.Name[:])
	dirData[11] = dirEntry.Attr

	nbytes, err := g.Pwrite_device(device, dirData, rootDirOffset)
	if err != nil {
		panic(fmt.Sprintf("failed to write directory entry: %s", err))
	}
	fmt.Printf("Wrote %d bytes for directory entry at offset %d\n", nbytes, rootDirOffset)

	// Write file data
	nbytes, err = g.Pwrite_device(device, []byte(content), fileDataOffset)
	if err != nil {
		panic(fmt.Sprintf("failed to write file data: %s", err))
	}
	fmt.Printf("Wrote %d bytes for file data at offset %d\n", nbytes, fileDataOffset)

	// Verification
	fmt.Println("\n=== Verification ===")
	
	// Read back directory entry
	dirBack, err := g.Pread_device(device, 32, rootDirOffset)
	if err != nil {
		panic(fmt.Sprintf("failed to read directory entry: %s", err))
	}
	
	// Extract and display filename
	var readName [11]byte
	copy(readName[:], dirBack[0:11])
	fmt.Printf("Directory entry name: %.11s\n", readName)
	
	// Read back file data
	dataBack, err := g.Pread_device(device, len(content), fileDataOffset)
	if err != nil {
		panic(fmt.Sprintf("failed to read file data: %s", err))
	}
	fmt.Printf("File data: %q\n", string(dataBack))

	fmt.Println("\n✓ Direct filesystem write completed!")
	fmt.Println("Note: This is a simplified example. Real filesystem manipulation")
	fmt.Println("would require parsing the specific filesystem format (FAT, NTFS, ext4, etc.)")
}

// Helper function to convert filename to 8.3 format
func make83Name(filename string) [11]byte {
	var name [11]byte
	nameStr := strings.ToUpper(filename)
	
	// Split name and extension
	parts := strings.Split(nameStr, ".")
	baseName := parts[0]
	var ext string
	if len(parts) > 1 {
		ext = parts[1]
	}
	
	// Copy base name (max 8 chars)
	if len(baseName) > 8 {
		baseName = baseName[:8]
	}
	copy(name[:len(baseName)], baseName)
	
	// Copy extension (max 3 chars)
	if len(ext) > 3 {
		ext = ext[:3]
	}
	copy(name[8:8+len(ext)], ext)
	
	// Fill remaining with spaces
	for i := len(baseName); i < 8; i++ {
		name[i] = ' '
	}
	for i := 8 + len(ext); i < 11; i++ {
		name[i] = ' '
	}
	
	return name
}
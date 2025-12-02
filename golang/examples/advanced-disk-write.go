/* Advanced example showing how to write data to disk images at sector granularity
 * without mounting filesystems. This demonstrates low-level disk manipulation.
 */

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"libguestfs.org/guestfs"
)

const (
	SectorSize = 512 // Standard disk sector size
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <disk.img>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "This example demonstrates various low-level writes to disk images\n")
		os.Exit(1)
	}

	diskImage := os.Args[1]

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

	// Example 1: Write to MBR (first sector)
	fmt.Println("\n=== Example 1: Writing custom data to MBR ===")
	mbrData := make([]byte, SectorSize)
	copy(mbrData, "LIBGUESTFS")
	
	// Write to sector 0 (MBR)
	nbytes, err := g.Pwrite_device(device, mbrData, 0)
	if err != nil {
		panic(fmt.Sprintf("failed to write MBR: %s", err))
	}
	fmt.Printf("Wrote %d bytes to MBR (sector 0)\n", nbytes)

	// Example 2: Write to a specific sector (e.g., sector 100)
	fmt.Println("\n=== Example 2: Writing to sector 100 ===")
	sector100 := int64(100)
	offset100 := sector100 * SectorSize
	
	sectorData := []byte("This is sector 100 - arbitrary data for testing")
	nbytes, err = g.Pwrite_device(device, sectorData, offset100)
	if err != nil {
		panic(fmt.Sprintf("failed to write to sector 100: %s", err))
	}
	fmt.Printf("Wrote %d bytes to sector 100 (offset %d)\n", nbytes, offset100)

	// Example 3: Write partition table entry
	fmt.Println("\n=== Example 3: Modifying partition table entry ===")
	// MBR partition table starts at offset 0x1BE (446)
	partTableOffset := int64(0x1BE)
	
	// Create a simple partition entry (32 bytes)
	partEntry := make([]byte, 32)
	// Boot indicator (0x80 = bootable, 0x00 = non-bootable)
	partEntry[0] = 0x80
	// Starting head, sector, cylinder
	partEntry[1] = 0x01
	partEntry[2] = 0x01
	partEntry[3] = 0x00
	// Partition type (0x83 = Linux)
	partEntry[4] = 0x83
	// Ending head, sector, cylinder  
	partEntry[5] = 0xFE
	partEntry[6] = 0xFF
	partEntry[7] = 0xFF
	// Relative sector (little endian)
	binary.LittleEndian.PutUint32(partEntry[8:12], 2048) // Start at sector 2048
	// Total sectors (little endian)
	binary.LittleEndian.PutUint32(partEntry[12:16], 102400) // 50MB partition

	nbytes, err = g.Pwrite_device(device, partEntry, partTableOffset)
	if err != nil {
		panic(fmt.Sprintf("failed to write partition entry: %s", err))
	}
	fmt.Printf("Wrote %d bytes to partition table entry at offset %d\n", nbytes, partTableOffset)

	// Example 4: Write data to arbitrary offset (e.g., 1MB mark)
	fmt.Println("\n=== Example 4: Writing to 1MB offset ===")
	offset1MB := int64(1024 * 1024) // 1MB
	data1MB := []byte("Data written at 1MB offset - this demonstrates arbitrary positioning")
	
	nbytes, err = g.Pwrite_device(device, data1MB, offset1MB)
	if err != nil {
		panic(fmt.Sprintf("failed to write at 1MB offset: %s", err))
	}
	fmt.Printf("Wrote %d bytes at offset %d (1MB mark)\n", nbytes, offset1MB)

	// Verification: Read back some of the data we wrote
	fmt.Println("\n=== Verification ===")
	
	// Read back MBR data
	mbrBack, err := g.Pread_device(device, 16, 0) // Read first 16 bytes
	if err != nil {
		panic(fmt.Sprintf("failed to read MBR: %s", err))
	}
	fmt.Printf("MBR first 16 bytes: %q\n", string(mbrBack))
	
	// Read back sector 100 data
	sector100Back, err := g.Pread_device(device, len(sectorData), offset100)
	if err != nil {
		panic(fmt.Sprintf("failed to read sector 100: %s", err))
	}
	fmt.Printf("Sector 100 data: %q\n", string(sector100Back))
	
	// Read back 1MB data
	data1MBBack, err := g.Pread_device(device, len(data1MB), offset1MB)
	if err != nil {
		panic(fmt.Sprintf("failed to read 1MB data: %s", err))
	}
	fmt.Printf("1MB data: %q\n", string(data1MBBack))

	fmt.Println("\n✓ All examples completed successfully!")
	fmt.Println("Note: This demonstrates low-level disk writing without mounting filesystems")
	fmt.Println("or launching virtual machines. Use with caution as this directly modifies disk images.")
}
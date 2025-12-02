/* Example showing how to write data to arbitrary positions in a disk image
 * without launching a virtual machine or mounting filesystems.
 * 
 * This demonstrates using the pwrite_device function to directly write
 * to specific offsets in the disk image.
 */

package main

import (
	"fmt"
	"os"
	"libguestfs.org/guestfs"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "usage: %s <disk.img> <offset> <data>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  disk.img - path to disk image file\n")
		fmt.Fprintf(os.Stderr, "  offset   - byte offset where to write data\n")
		fmt.Fprintf(os.Stderr, "  data     - data string to write\n")
		os.Exit(1)
	}

	diskImage := os.Args[1]
	var offset int64
	_, err := fmt.Sscanf(os.Args[2], "%d", &offset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing offset: %v\n", err)
		os.Exit(1)
	}
	data := os.Args[3]

	fmt.Printf("Writing %q to %s at offset %d\n", data, diskImage, offset)

	// Create a libguestfs handle
	g, errno := guestfs.Create()
	if errno != nil {
		panic(fmt.Sprintf("could not create handle: %s", errno))
	}
	defer g.Close()

	// Set trace flag to see what's happening
	g.Set_trace(true)

	// Add the disk image to libguestfs
	// Note: We add it as writable since we want to modify it
	optargs := guestfs.OptargsAdd_drive{
		Format_is_set: true,
		Format:        "raw", // Assuming raw format, adjust as needed
		Readonly_is_set: true,
		Readonly:      false, // We need write access
	}
	if err := g.Add_drive(diskImage, &optargs); err != nil {
		panic(fmt.Sprintf("failed to add drive: %s", err))
	}

	// Launch the libguestfs backend
	// This is necessary but doesn't launch a full virtual machine
	// It just initializes the libguestfs framework
	fmt.Println("Launching libguestfs backend...")
	if err := g.Launch(); err != nil {
		panic(fmt.Sprintf("failed to launch: %s", err))
	}
	defer g.Shutdown()

	// Get the list of devices
	devices, err := g.List_devices()
	if err != nil {
		panic(fmt.Sprintf("failed to list devices: %s", err))
	}
	if len(devices) == 0 {
		panic("no devices found")
	}

	fmt.Printf("Found device: %s\n", devices[0])

	// Use pwrite_device to write data directly to the device at the specified offset
	// This writes directly to the disk image without mounting any filesystem
	fmt.Printf("Writing %d bytes to device %s at offset %d\n", len(data), devices[0], offset)
	
	nbytes, err := g.Pwrite_device(devices[0], []byte(data), offset)
	if err != nil {
		panic(fmt.Sprintf("failed to write to device: %s", err))
	}

	fmt.Printf("Successfully wrote %d bytes\n", nbytes)

	// Verify the write by reading back the data
	fmt.Printf("Verifying write by reading back %d bytes from offset %d\n", len(data), offset)
	
	readData, err := g.Pread_device(devices[0], len(data), offset)
	if err != nil {
		panic(fmt.Sprintf("failed to read from device: %s", err))
	}

	fmt.Printf("Read back: %q\n", string(readData))
	
	if string(readData) == data {
		fmt.Println("✓ Write verification successful!")
	} else {
		fmt.Println("✗ Write verification failed!")
	}
}
/* Complete example showing how to implement direct disk image writing
 * in Go without launching virtual machines. This example provides a
 * comprehensive interface for various disk manipulation tasks.
 */

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Mock interface definitions - these would be generated from the actual libguestfs bindings
// In a real implementation, these would be in the libguestfs.org/guestfs package

type Guestfs struct {
	// Mock implementation
}

type OptargsAdd_drive struct {
	Format_is_set bool
	Format        string
	Readonly_is_set bool
	Readonly      bool
}

func Create() (*Guestfs, error) {
	return &Guestfs{}, nil
}

func (g *Guestfs) Close() error {
	return nil
}

func (g *Guestfs) Set_trace(trace bool) {
	// Mock implementation
}

func (g *Guestfs) Add_drive(filename string, optargs *OptargsAdd_drive) error {
	// Mock implementation
	return nil
}

func (g *Guestfs) Launch() error {
	// Mock implementation
	return nil
}

func (g *Guestfs) Shutdown() error {
	// Mock implementation
	return nil
}

func (g *Guestfs) List_devices() ([]string, error) {
	return []string{"/dev/sda"}, nil
}

func (g *Guestfs) Pwrite_device(device string, data []byte, offset int64) (int, error) {
	// In a real implementation, this would call the actual libguestfs function
	fmt.Printf("Mock: Writing %d bytes to %s at offset %d\n", len(data), device, offset)
	return len(data), nil
}

func (g *Guestfs) Pread_device(device string, count int, offset int64) ([]byte, error) {
	// In a real implementation, this would call the actual libguestfs function
	fmt.Printf("Mock: Reading %d bytes from %s at offset %d\n", count, device, offset)
	return make([]byte, count), nil
}

// Real implementation would use the actual libguestfs Go bindings
// The above is just for demonstration purposes

// DiskWriter provides a high-level interface for direct disk writing
type DiskWriter struct {
	g       *Guestfs
	device  string
}

// NewDiskWriter creates a new DiskWriter instance
func NewDiskWriter(imagePath string) (*DiskWriter, error) {
	g, err := Create()
	if err != nil {
		return nil, fmt.Errorf("failed to create guestfs handle: %v", err)
	}

	// Configure the drive
	optargs := &OptargsAdd_drive{
		Format_is_set: true,
		Format:        "raw",
		Readonly_is_set: true,
		Readonly:      false,
	}

	if err := g.Add_drive(imagePath, optargs); err != nil {
		g.Close()
		return nil, fmt.Errorf("failed to add drive: %v", err)
	}

	// Launch the backend
	if err := g.Launch(); err != nil {
		g.Close()
		return nil, fmt.Errorf("failed to launch: %v", err)
	}

	// Get the device
	devices, err := g.List_devices()
	if err != nil {
		g.Shutdown()
		g.Close()
		return nil, fmt.Errorf("failed to list devices: %v", err)
	}

	if len(devices) == 0 {
		g.Shutdown()
		g.Close()
		return nil, fmt.Errorf("no devices found")
	}

	return &DiskWriter{
		g:      g,
		device: devices[0],
	}, nil
}

// Close closes the DiskWriter and cleans up resources
func (dw *DiskWriter) Close() error {
	if dw.g != nil {
		dw.g.Shutdown()
		dw.g.Close()
	}
	return nil
}

// WriteBytes writes raw bytes to the specified offset
func (dw *DiskWriter) WriteBytes(data []byte, offset int64) (int, error) {
	return dw.g.Pwrite_device(dw.device, data, offset)
}

// WriteString writes a string to the specified offset
func (dw *DiskWriter) WriteString(s string, offset int64) (int, error) {
	return dw.WriteBytes([]byte(s), offset)
}

// WriteSector writes data to a specific sector (512-byte aligned)
func (dw *DiskWriter) WriteSector(data []byte, sector int) (int, error) {
	offset := int64(sector * 512)
	return dw.WriteBytes(data, offset)
}

// ReadBytes reads raw bytes from the specified offset
func (dw *DiskWriter) ReadBytes(count int, offset int64) ([]byte, error) {
	return dw.g.Pread_device(dw.device, count, offset)
}

// ReadString reads a string from the specified offset
func (dw *DiskWriter) ReadString(count int, offset int64) (string, error) {
	data, err := dw.ReadBytes(count, offset)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteMBR writes data to the Master Boot Record (first sector)
func (dw *DiskWriter) WriteMBR(data []byte) error {
	if len(data) > 512 {
		return fmt.Errorf("MBR data must be <= 512 bytes")
	}
	
	// Pad to 512 bytes if necessary
	mbrData := make([]byte, 512)
	copy(mbrData, data)
	
	// Write MBR signature (0x55AA) at the end
	mbrData[510] = 0x55
	mbrData[511] = 0xAA
	
	_, err := dw.WriteSector(mbrData, 0)
	return err
}

// WritePartitionEntry writes a partition entry to the MBR partition table
func (dw *DiskWriter) WritePartitionEntry(entry int, bootable bool, partType byte, 
											startSector, totalSectors uint32) error {
	if entry < 0 || entry > 3 {
		return fmt.Errorf("partition entry must be 0-3")
	}
	
	// Partition table starts at offset 0x1BE (446)
	offset := int64(0x1BE + entry*16)
	
	entryData := make([]byte, 16)
	
	if bootable {
		entryData[0] = 0x80 // Bootable
	} else {
		entryData[0] = 0x00 // Non-bootable
	}
	
	// Partition type
	entryData[4] = partType
	
	// Starting sector (little endian)
	binary.LittleEndian.PutUint32(entryData[8:12], startSector)
	
	// Total sectors (little endian)
	binary.LittleEndian.PutUint32(entryData[12:16], totalSectors)
	
	_, err := dw.WriteBytes(entryData, offset)
	return err
}

// Utility functions for common operations

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <command> [args...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Commands:\n")
		fmt.Fprintf(os.Stderr, "  write <image> <offset> <data>     - Write data to offset\n")
		fmt.Fprintf(os.Stderr, "  sector <image> <sector> <data>     - Write data to sector\n")
		fmt.Fprintf(os.Stderr, "  mbr <image> <data>                - Write to MBR\n")
		fmt.Fprintf(os.Stderr, "  partition <image> <entry> <type> <start> <size> - Write partition entry\n")
		fmt.Fprintf(os.Stderr, "  read <image> <offset> <count>     - Read data from offset\n")
		os.Exit(1)
	}

	command := os.Args[1]
	
	switch command {
	case "write":
		if len(os.Args) < 5 {
			fmt.Fprintf(os.Stderr, "Usage: %s write <image> <offset> <data>\n", os.Args[0])
			os.Exit(1)
		}
		handleWriteCommand(os.Args[2:])
		
	case "sector":
		if len(os.Args) < 5 {
			fmt.Fprintf(os.Stderr, "Usage: %s sector <image> <sector> <data>\n", os.Args[0])
			os.Exit(1)
		}
		handleSectorCommand(os.Args[2:])
		
	case "mbr":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Usage: %s mbr <image> <data>\n", os.Args[0])
			os.Exit(1)
		}
		handleMBRCommand(os.Args[2:])
		
	case "partition":
		if len(os.Args) < 7 {
			fmt.Fprintf(os.Stderr, "Usage: %s partition <image> <entry> <type> <start> <size>\n", os.Args[0])
			os.Exit(1)
		}
		handlePartitionCommand(os.Args[2:])
		
	case "read":
		if len(os.Args) < 5 {
			fmt.Fprintf(os.Stderr, "Usage: %s read <image> <offset> <count>\n", os.Args[0])
			os.Exit(1)
		}
		handleReadCommand(os.Args[2:])
		
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func handleWriteCommand(args []string) {
	imagePath := args[0]
	offset, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid offset: %v\n", err)
		os.Exit(1)
	}
	data := strings.Join(args[2:], " ")
	
	dw, err := NewDiskWriter(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer dw.Close()
	
	nbytes, err := dw.WriteString(data, offset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Write error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Wrote %d bytes to offset %d\n", nbytes, offset)
}

func handleSectorCommand(args []string) {
	imagePath := args[0]
	sector, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid sector: %v\n", err)
		os.Exit(1)
	}
	data := strings.Join(args[2:], " ")
	
	dw, err := NewDiskWriter(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer dw.Close()
	
	nbytes, err := dw.WriteSector([]byte(data), sector)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Write error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Wrote %d bytes to sector %d\n", nbytes, sector)
}

func handleMBRCommand(args []string) {
	imagePath := args[0]
	data := args[1]
	
	dw, err := NewDiskWriter(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer dw.Close()
	
	err = dw.WriteMBR([]byte(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "MBR write error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Wrote %d bytes to MBR\n", len(data))
}

func handlePartitionCommand(args []string) {
	imagePath := args[0]
	entry, err := strconv.Atoi(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid partition entry: %v\n", err)
		os.Exit(1)
	}
	
	partType, err := strconv.ParseUint(args[2], 0, 8)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid partition type: %v\n", err)
		os.Exit(1)
	}
	
	startSector, err := strconv.ParseUint(args[3], 0, 32)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid start sector: %v\n", err)
		os.Exit(1)
	}
	
	totalSectors, err := strconv.ParseUint(args[4], 0, 32)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid total sectors: %v\n", err)
		os.Exit(1)
	}
	
	dw, err := NewDiskWriter(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer dw.Close()
	
	err = dw.WritePartitionEntry(entry, false, byte(partType), 
								 uint32(startSector), uint32(totalSectors))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Partition write error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Wrote partition entry %d (type 0x%02X, start %d, size %d)\n", 
		entry, partType, startSector, totalSectors)
}

func handleReadCommand(args []string) {
	imagePath := args[0]
	offset, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid offset: %v\n", err)
		os.Exit(1)
	}
	
	count, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid count: %v\n", err)
		os.Exit(1)
	}
	
	dw, err := NewDiskWriter(imagePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer dw.Close()
	
	data, err := dw.ReadBytes(count, offset)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Read %d bytes from offset %d: %q\n", len(data), offset, string(data))
}
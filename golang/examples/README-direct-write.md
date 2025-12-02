# Direct Disk Image Writing Examples

This directory contains comprehensive examples demonstrating how to write data to disk images at arbitrary positions without launching virtual machines or mounting filesystems, using libguestfs.

## Overview

These examples demonstrate the use of libguestfs's `pwrite_device` function, which allows direct writes to disk devices at specific byte offsets. This approach:

- **Does not require virtual machine startup**
- **Does not require filesystem mounting**
- **Provides direct access to disk image contents**
- **Works at the block device level**
- **Enables low-level disk manipulation**

## Key Features

- **Direct device access**: Write directly to disk images at byte or sector granularity
- **No VM overhead**: Avoid the cost of starting a full virtual machine
- **Flexible positioning**: Write to any offset in the disk image
- **Multiple interfaces**: Both C and Go implementations
- **Comprehensive tooling**: Complete command-line interface for various operations

## Files in This Directory

### Core Examples

1. **direct-write-example.c** - C implementation showing basic pwrite_device usage
2. **direct-disk-tool.go** - Comprehensive Go tool with multiple operations
3. **write-to-image-offset.go** - Simple Go example for basic offset writing
4. **advanced-disk-write.go** - Advanced Go example with sector-level operations
5. **direct-fs-write.go** - Go example showing direct filesystem manipulation

### Documentation and Build

6. **README-direct-write.md** - This documentation file
7. **Makefile** - Build system for compiling and testing examples

## Quick Start

### Prerequisites

- libguestfs development libraries
- Go development environment (for Go examples)
- C compiler (for C examples)
- Basic understanding of disk structures

### Building

```bash
# Build all examples
make all

# Build only C examples
make c-example

# Build only Go examples  
make go-example

# Run basic tests
make test

# Show usage examples
make examples
```

## Examples Usage

### 1. Basic Offset Writing

**C Example:**
```bash
./direct-write-example disk.img 1024 "Hello World"
```

**Go Example:**
```bash
./direct-disk-tool write disk.img 1024 "Hello World"
```

### 2. Sector-Level Writing

```bash
# Write to sector 100 (512-byte sectors)
./direct-disk-tool sector disk.img 100 "Sector 100 data"
```

### 3. MBR (Master Boot Record) Operations

```bash
# Write to MBR (first sector)
./direct-disk-tool mbr disk.img "Custom MBR data"
```

### 4. Partition Table Manipulation

```bash
# Write partition entry 0 (Linux partition, starting at sector 2048, 50MB)
./direct-disk-tool partition disk.img 0 0x83 2048 102400

# Common partition types:
# 0x83 - Linux
# 0x07 - NTFS/exFAT
# 0x0C - FAT32 LBA
# 0x82 - Linux Swap
# 0xEE - GPT Protective
```

### 5. Data Verification

```bash
# Read data from specific offset
./direct-disk-tool read disk.img 1024 11
```

## Advanced Examples

### Creating a Partitioned Test Disk

```bash
make test-disk
```

This creates a 100MB disk with:
- Custom MBR
- Two partition entries (Linux and NTFS)
- Proper partition table structure

### Forensic Analysis Demo

```bash
make forensic-demo
```

Demonstrates:
- Reading MBR and partition table
- Writing hidden data to partitions
- Verifying data integrity

## Technical Details

### Required libguestfs Functions

These examples rely on these key libguestfs functions:

- `Create()` - Create libguestfs handle
- `Add_drive()` - Add disk image to the handle
- `Launch()` - Initialize libguestfs backend (not a full VM)
- `Pwrite_device(device, data, offset)` - Write data to device at offset
- `Pread_device(device, count, offset)` - Read data from device at offset
- `Shutdown()` - Clean shutdown

### Disk Structure Knowledge

Effective use requires understanding:

- **MBR Structure**: First 512 bytes, partition table at offset 0x1BE
- **Sector Size**: Standard 512 bytes (can vary with advanced formats)
- **Partition Types**: Hex codes for different filesystem types
- **Endianess**: Little-endian for x86 systems
- **Filesystem Layouts**: FAT, NTFS, ext4 structures for direct FS manipulation

### Offset Calculations

- **Byte offsets**: Direct byte positioning
- **Sector offsets**: `sector_number * 512`
- **MBR partition table**: `0x1BE + entry_number * 16`
- **Common locations**:
  - MBR: 0-511
  - Partition table: 446-509
  - Extended partitions: Variable
  - GPT header: Usually sector 1

## Use Cases

These techniques are valuable for:

### System Administration
- **Boot repair**: Fix corrupted MBR or boot sectors
- **Partition management**: Direct partition table manipulation
- **Disk recovery**: Recover data from damaged filesystems

### Development and Testing
- **Test image creation**: Prepare custom disk images for testing
- **Automation**: Automated disk image preparation
- **CI/CD pipelines**: Programmatic disk image modification

### Security and Forensics
- **Forensic analysis**: Direct disk image examination
- **Data recovery**: Recover data from unmounted filesystems
- **Security research**: Analyze disk structures and malware

### Virtualization and Cloud
- **Image preparation**: Prepare VM images before deployment
- **Template customization**: Customize base images
- **Bulk operations**: Modify multiple disk images efficiently

## Safety Considerations

### ⚠️ Important Warnings

1. **Direct Modification**: These examples directly modify disk images
2. **No Safety Nets**: No built-in protection against corruption
3. **Data Loss Risk**: Incorrect offsets can corrupt important data
4. **Backup Required**: Always backup important disk images

### Best Practices

```bash
# Always work with copies
cp important.img working-copy.img

# Test with disposable images first
dd if=/dev/zero of=test.img bs=1M count=10

# Verify writes immediately
./direct-disk-tool write test.img 1024 "test"
./direct-disk-tool read test.img 1024 4

# Use descriptive comments when automating
# Write partition 1: Linux, start 2048, size 50MB
./direct-disk-tool partition disk.img 0 0x83 2048 102400
```

### Common Pitfalls to Avoid

- **Off-by-one errors**: Be careful with offset calculations
- **Endianess issues**: Remember little-endian for x86
- **Sector alignment**: Some operations require sector alignment
- **Partition conflicts**: Don't overlap partition ranges
- **MBR corruption**: Protect the MBR signature (0x55AA)

## Real-World Examples

### Creating a Bootable Disk

```bash
# Create 1GB disk image
dd if=/dev/zero of=bootable.img bs=1M count=1024

# Write MBR with boot code
./direct-disk-tool mbr bootable.img "$(cat bootloader.bin)"

# Add partition for OS
./direct-disk-tool partition bootable.img 0 0x83 2048 2097152

# Write filesystem data to partition
./direct-disk-tool write bootable.img 1048576 "$(cat filesystem.img)"
```

### Hiding Data in Unused Sectors

```bash
# Find unused sector (example: sector 1000)
./direct-disk-tool sector disk.img 1000 "Secret message here"

# Later retrieve it
./direct-disk-tool read disk.img 512000 20
```

### Rapid Disk Image Customization

```bash
#!/bin/bash
# bulk-customize.sh - Customize multiple disk images

for img in base-images/*.img; do
    echo "Customizing $img..."
    ./direct-disk-tool write "$img" 1024 "Customized on $(date)"
    ./direct-disk-tool partition "$img" 0 0x83 2048 102400
done
```

## Performance Considerations

- **Direct I/O**: Bypasses filesystem caching for direct access
- **Large Writes**: More efficient than many small writes
- **Alignment**: Sector-aligned writes are typically faster
- **Batch Operations**: Group multiple operations when possible

## Troubleshooting

### Common Issues

1. **Permission Denied**: Ensure write permissions on disk image
2. **Device Busy**: Make sure image isn't mounted or in use
3. **Invalid Offset**: Check offset calculations and image size
4. **Format Issues**: Ensure correct disk format (raw, qcow2, etc.)

### Debug Mode

Enable libguestfs tracing to see detailed operations:

```c
// C
guestfs_set_trace(g, 1);
```

```go
// Go
g.Set_trace(true)
```

## Further Reading

- **libguestfs documentation**: http://libguestfs.org/
- **MBR specification**: IBM PC BIOS documentation
- **Partition types**: Wikipedia "Partition type"
- **Filesystem specifications**: FAT, NTFS, ext4 documentation
- **Go bindings**: libguestfs source code generator/golang.ml

## Contributing

To extend these examples:

1. Add new operations to `direct-disk-tool.go`
2. Update the Makefile with new targets
3. Document new features in this README
4. Test with various disk image formats

## License

These examples follow the same liberal license as libguestfs examples. See the main libguestfs COPYING files for details.
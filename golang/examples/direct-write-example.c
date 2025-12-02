/* C example demonstrating direct disk image writing without VM startup
 * This shows the equivalent functionality that would be used in Go
 */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <guestfs.h>

int main(int argc, char *argv[])
{
    if (argc < 4) {
        fprintf(stderr, "usage: %s <disk.img> <offset> <data>\n", argv[0]);
        return 1;
    }

    const char *disk_image = argv[1];
    long offset = atol(argv[2]);
    const char *data = argv[3];
    size_t data_len = strlen(data);

    printf("Writing %zu bytes to %s at offset %ld\n", data_len, disk_image, offset);

    // Create libguestfs handle
    guestfs_h *g = guestfs_create();
    if (g == NULL) {
        perror("failed to create handle");
        return 1;
    }

    // Set trace flag to see what's happening
    guestfs_set_trace(g, 1);

    // Add the disk image
    if (guestfs_add_drive_opts(g, disk_image,
                               GUESTFS_ADD_DRIVE_OPTS_FORMAT, "raw",
                               GUESTFS_ADD_DRIVE_OPTS_READONLY, 0,
                               -1) == -1) {
        fprintf(stderr, "failed to add drive: %s\n", guestfs_last_error(g));
        guestfs_close(g);
        return 1;
    }

    // Launch the libguestfs backend
    printf("Launching libguestfs backend...\n");
    if (guestfs_launch(g) == -1) {
        fprintf(stderr, "failed to launch: %s\n", guestfs_last_error(g));
        guestfs_close(g);
        return 1;
    }

    // Get the list of devices
    char **devices = guestfs_list_devices(g);
    if (devices == NULL) {
        fprintf(stderr, "failed to list devices: %s\n", guestfs_last_error(g));
        guestfs_shutdown(g);
        guestfs_close(g);
        return 1;
    }

    if (devices[0] == NULL) {
        fprintf(stderr, "no devices found\n");
        guestfs_free_string_list(devices);
        guestfs_shutdown(g);
        guestfs_close(g);
        return 1;
    }

    printf("Found device: %s\n", devices[0]);

    // Use pwrite_device to write data directly to the device at the specified offset
    printf("Writing %zu bytes to device %s at offset %ld\n", data_len, devices[0], offset);
    
    ssize_t nbytes = guestfs_pwrite_device(g, devices[0], data, data_len, offset);
    if (nbytes == -1) {
        fprintf(stderr, "failed to write to device: %s\n", guestfs_last_error(g));
        guestfs_free_string_list(devices);
        guestfs_shutdown(g);
        guestfs_close(g);
        return 1;
    }

    printf("Successfully wrote %zd bytes\n", nbytes);

    // Verify the write by reading back the data
    printf("Verifying write by reading back %zu bytes from offset %ld\n", data_len, offset);
    
    char *read_data = guestfs_pread_device(g, devices[0], data_len, offset);
    if (read_data == NULL) {
        fprintf(stderr, "failed to read from device: %s\n", guestfs_last_error(g));
        guestfs_free_string_list(devices);
        guestfs_shutdown(g);
        guestfs_close(g);
        return 1;
    }

    printf("Read back: \"%s\"\n", read_data);
    
    if (memcmp(read_data, data, data_len) == 0) {
        printf("✓ Write verification successful!\n");
    } else {
        printf("✗ Write verification failed!\n");
    }

    free(read_data);
    guestfs_free_string_list(devices);
    guestfs_shutdown(g);
    guestfs_close(g);

    return 0;
}
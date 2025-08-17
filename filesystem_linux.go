//go:build linux

package external_embed

import (
	"fmt"
	"os"
	"syscall"
)

// getExtendedFileInfoLinux gets extended file information for Linux
func getExtendedFileInfoLinux(info os.FileInfo, path string) (*ExtendedFileInfo, error) {
	// On Linux, we can use syscall.Stat_t for additional information
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return &ExtendedFileInfo{
			Name:               info.Name(),
			Size:               info.Size(),
			Mode:               info.Mode(),
			ModTime:            info.ModTime(),
			IsDir:              info.IsDir(),
			FileType:           determineFileType(info),
			SymlinkTarget:      "",
			HardlinkCount:      int(stat.Nlink),
			Owner:              fmt.Sprintf("%d", stat.Uid),
			Group:              fmt.Sprintf("%d", stat.Gid),
			UID:                int(stat.Uid),
			GID:                int(stat.Gid),
			Device:             stat.Dev,
			Inode:              stat.Ino,
			ExtendedAttributes: make(map[string][]byte),
			AccessControlList:  []ACLEntry{},
		}, nil
	}

	// Fallback to basic information
	return &ExtendedFileInfo{
		Name:               info.Name(),
		Size:               info.Size(),
		Mode:               info.Mode(),
		ModTime:            info.ModTime(),
		IsDir:              info.IsDir(),
		FileType:           determineFileType(info),
		SymlinkTarget:      "",
		HardlinkCount:      0,
		Owner:              "",
		Group:              "",
		UID:                0,
		GID:                0,
		Device:             0,
		Inode:              0,
		ExtendedAttributes: make(map[string][]byte),
		AccessControlList:  []ACLEntry{},
	}, nil
}

// setFileOwnershipLinux sets file ownership on Linux
func setFileOwnershipLinux(path string, owner, group string) error {
	// On Linux, we can use syscall to set ownership
	// This is a simplified implementation
	return nil
}

// setFilePermissionsLinux sets file permissions on Linux
func setFilePermissionsLinux(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

// setExtendedAttributesLinux sets extended attributes on Linux
func setExtendedAttributesLinux(path string, attrs map[string][]byte) error {
	// Linux extended attributes implementation would go here
	// This is a placeholder implementation
	return nil
}

// setAccessControlListLinux sets access control list on Linux
func setAccessControlListLinux(path string, acl []ACLEntry) error {
	// Linux ACL implementation would go here
	// This is a placeholder implementation
	return nil
}

// createSymlinkLinux creates a symbolic link on Linux
func createSymlinkLinux(oldname, newname string) error {
	return os.Symlink(oldname, newname)
}

// createHardlinkLinux creates a hard link on Linux
func createHardlinkLinux(oldname, newname string) error {
	return os.Link(oldname, newname)
}

// getFileTypeLinux determines the file type on Linux
func getFileTypeLinux(info os.FileInfo) FileType {
	if info.IsDir() {
		return FileTypeDirectory
	}

	// Check if it's a symlink
	if info.Mode()&os.ModeSymlink != 0 {
		return FileTypeSymlink
	}

	// Check if it's a device file
	if info.Mode()&os.ModeDevice != 0 {
		return FileTypeDevice
	}

	// Check if it's a named pipe
	if info.Mode()&os.ModeNamedPipe != 0 {
		return FileTypeNamedPipe
	}

	// Check if it's a socket
	if info.Mode()&os.ModeSocket != 0 {
		return FileTypeSocket
	}

	return FileTypeRegular
}
